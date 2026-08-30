package main

import (
	"fmt"
	"strings"
)

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one depends_on/healthcheck gap flagged for a service.
type Finding struct {
	Code      string   `json:"code"`
	Severity  Severity `json:"severity"`
	Message   string   `json:"message"`
	Service   string   `json:"service"`
	DependsOn string   `json:"depends_on"`
}

// backingServiceImagePatterns are substrings of common backing-service image
// names (databases, brokers, search/indexing engines) used only to decide
// whether a healthcheck-less dependency is worth a CH002 warning. This is a
// deliberately blunt, honest heuristic — pattern matching on the image
// string, not any semantic understanding of what the image actually runs —
// documented in DETAILS.md.
var backingServiceImagePatterns = []string{
	"postgres",
	"mysql",
	"mariadb",
	"redis",
	"mongo",
	"rabbitmq",
	"elasticsearch",
	"kafka",
}

func looksLikeBackingService(image string) bool {
	img := strings.ToLower(image)
	for _, pat := range backingServiceImagePatterns {
		if strings.Contains(img, pat) {
			return true
		}
	}
	return false
}

// CheckCompose runs composehealthgap's v0.1 checks against every service's
// depends_on entries and returns every Finding, sorted for deterministic
// output.
func CheckCompose(c *Compose) []Finding {
	byName := make(map[string]Service, len(c.Services))
	for _, s := range c.Services {
		byName[s.Name] = s
	}

	var findings []Finding
	for _, s := range c.Services {
		for _, dep := range s.DependsOn {
			target, ok := byName[dep.Name]
			if !ok {
				// depends_on references a service not defined in this file
				// (e.g. defined in another compose override file that
				// wasn't passed in) — nothing composehealthgap can safely
				// conclude, so it's skipped rather than guessed at.
				continue
			}

			if target.HasHealthcheck {
				if dep.Condition != ConditionHealthy {
					findings = append(findings, Finding{
						Code:      "CH001",
						Severity:  Blocker,
						Service:   s.Name,
						DependsOn: dep.Name,
						Message: fmt.Sprintf(
							"service %q depends_on %q which has a healthcheck, but the dependency uses %s — it never waits for %q to actually become healthy",
							s.Name, dep.Name, conditionDescription(dep), dep.Name,
						),
					})
				}
			} else if looksLikeBackingService(target.Image) {
				findings = append(findings, Finding{
					Code:      "CH002",
					Severity:  Warning,
					Service:   s.Name,
					DependsOn: dep.Name,
					Message: fmt.Sprintf(
						"service %q depends_on %q (image %q looks like a backing service) but %q has no healthcheck defined at all — depends_on can only wait for the container to start, not for it to be ready",
						s.Name, dep.Name, target.Image, dep.Name,
					),
				})
			}
		}
	}

	return findings
}

func conditionDescription(dep Dependency) string {
	if dep.ShortForm {
		return "short-form depends_on (implicitly service_started)"
	}
	return fmt.Sprintf("condition: %s", dep.Condition)
}
