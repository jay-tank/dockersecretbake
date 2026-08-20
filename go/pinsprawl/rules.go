package main

import (
	"fmt"
	"sort"
)

// Severity of a finding.
type Severity string

const (
	Blocker Severity = "blocker"
	Warn    Severity = "warn"
)

// Finding is one reported issue.
type Finding struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
}

// CheckResult groups findings for a scan.
type CheckResult struct {
	Findings []Finding
}

// Check runs all v0.1 rules against a scan result:
//
//	PS001 (blocker) - same provider source pinned with different, non-identical
//	                   version constraints across modules
//	PS002 (warn)     - a required_providers entry declares a source but no
//	                   version constraint at all (fully floating)
//	PS003 (warn)     - modules declare different terraform required_version
//	                   constraints
func Check(res *ScanResult) []Finding {
	var findings []Finding
	findings = append(findings, checkConflictingVersions(res.Pins)...)
	findings = append(findings, checkUnpinned(res.Pins)...)
	findings = append(findings, checkRequiredVersionDrift(res.Modules)...)

	sort.SliceStable(findings, func(i, j int) bool {
		return findings[i].Rule < findings[j].Rule
	})
	return findings
}

func checkConflictingVersions(pins []ProviderPin) []Finding {
	var findings []Finding

	// group by provider source (fallback to name if source is empty)
	type key struct{ source string }
	groups := map[string][]ProviderPin{}
	for _, p := range pins {
		if p.Version == "" {
			continue
		}
		k := p.Source
		if k == "" {
			k = "hashicorp/" + p.Name
		}
		groups[k] = append(groups[k], p)
	}

	sources := make([]string, 0, len(groups))
	for s := range groups {
		sources = append(sources, s)
	}
	sort.Strings(sources)

	for _, source := range sources {
		group := groups[source]
		constraints := map[string][]string{} // version -> modules
		for _, p := range group {
			constraints[p.Version] = append(constraints[p.Version], p.Module)
		}
		if len(constraints) <= 1 {
			continue
		}
		versions := make([]string, 0, len(constraints))
		for v := range constraints {
			versions = append(versions, v)
		}
		sort.Strings(versions)

		desc := ""
		for i, v := range versions {
			mods := constraints[v]
			sort.Strings(mods)
			if i > 0 {
				desc += "; "
			}
			desc += fmt.Sprintf("%q in %v", v, mods)
		}

		findings = append(findings, Finding{
			Rule:     "PS001",
			Severity: Blocker,
			Message:  fmt.Sprintf("provider %s has conflicting version constraints across modules: %s", source, desc),
		})
	}

	return findings
}

func checkUnpinned(pins []ProviderPin) []Finding {
	var findings []Finding
	for _, p := range pins {
		if p.Source == "" {
			continue
		}
		if !p.HasEntry {
			findings = append(findings, Finding{
				Rule:     "PS002",
				Severity: Warn,
				Message:  fmt.Sprintf("module %s: provider %q (%s) has no version constraint", p.Module, p.Name, p.Source),
			})
		}
	}
	return findings
}

func checkRequiredVersionDrift(modules []ModuleInfo) []Finding {
	var findings []Finding
	constraints := map[string][]string{}
	for _, m := range modules {
		if m.RequiredVersion == "" {
			continue
		}
		constraints[m.RequiredVersion] = append(constraints[m.RequiredVersion], m.Module)
	}
	if len(constraints) <= 1 {
		return findings
	}
	versions := make([]string, 0, len(constraints))
	for v := range constraints {
		versions = append(versions, v)
	}
	sort.Strings(versions)

	desc := ""
	for i, v := range versions {
		mods := constraints[v]
		sort.Strings(mods)
		if i > 0 {
			desc += "; "
		}
		desc += fmt.Sprintf("%q in %v", v, mods)
	}

	findings = append(findings, Finding{
		Rule:     "PS003",
		Severity: Warn,
		Message:  fmt.Sprintf("terraform required_version differs across modules: %s", desc),
	})
	return findings
}
