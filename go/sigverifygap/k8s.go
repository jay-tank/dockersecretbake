package main

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// ImageLineIgnored reports whether the raw source line carrying this image
// reference has the inline ignore marker, or whether the image string or
// file path matches a loaded .sigverifygapignore pattern. It scans the raw
// file text directly (not the parsed YAML) because YAML parsing strips
// comments, which is where the inline marker lives.
func ImageLineIgnored(relPath string, content []byte, image string, ignores *IgnoreList) bool {
	if ignores.Matches(relPath, image) {
		return true
	}
	for _, line := range strings.Split(string(content), "\n") {
		if strings.Contains(line, image) && strings.Contains(line, "image") {
			if strings.Contains(line, ignoreMarker) {
				return true
			}
		}
	}
	return false
}

// workloadKinds are the Kubernetes kinds whose pod template carries the
// image references this tool cares about.
var workloadKinds = map[string]bool{
	"deployment":  true,
	"pod":         true,
	"daemonset":   true,
	"statefulset": true,
}

// ImageRef is one container image reference found in a workload manifest.
type ImageRef struct {
	File  string
	Line  int
	Kind  string
	Name  string // metadata.name of the owning object, best-effort
	Image string
}

// IsK8sManifestCandidate reports whether relPath is worth attempting to
// parse as a Kubernetes/Helm-templated manifest: any YAML file that is not
// already claimed as a GitHub Actions workflow or GitLab CI file.
func IsK8sManifestCandidate(relPath string) bool {
	if !hasYAMLExt(filepath_ToSlash(relPath)) {
		return false
	}
	return !IsGithubWorkflowPath(relPath) && !IsGitlabCIPath(relPath)
}

// ScanK8sManifest parses every YAML document in content and returns:
//   - every workload image reference found (Deployment/Pod/DaemonSet/StatefulSet)
//   - whether any document in this file is a recognized image-verification
//     policy resource (Kyverno ClusterImagePolicy/ImageVerificationPolicy,
//     Connaisseur ImagePolicy, or a Kyverno ClusterPolicy whose spec text
//     contains "verifyImages")
//
// Unparsable YAML (e.g. a Helm template with unresolved {{ }} directives) is
// not an error here — it is skipped, since this tool has no template
// engine; only documents that parse as plain YAML are inspected.
func ScanK8sManifest(relPath string, content []byte) (refs []ImageRef, hasPolicy bool) {
	// Skip files containing Helm/Go-template directives entirely — a
	// partial parse of a templated manifest produces more noise than
	// signal, and this is a static, template-free v0.1.
	if strings.Contains(string(content), "{{") {
		return nil, false
	}

	decoder := yaml.NewDecoder(strings.NewReader(string(content)))
	for {
		var doc map[string]any
		err := decoder.Decode(&doc)
		if err != nil {
			break
		}
		if doc == nil {
			continue
		}

		kind, _ := doc["kind"].(string)
		kindLower := strings.ToLower(kind)

		if isPolicyKind(kindLower, doc) {
			hasPolicy = true
		}

		if workloadKinds[kindLower] {
			name := metadataName(doc)
			for _, img := range extractImages(doc, kindLower) {
				refs = append(refs, ImageRef{
					File:  relPath,
					Kind:  kind,
					Name:  name,
					Image: img,
				})
			}
		}
	}
	return refs, hasPolicy
}

func isPolicyKind(kindLower string, doc map[string]any) bool {
	for _, pk := range policyKinds {
		if kindLower == pk {
			return true
		}
	}
	if kindLower == "clusterpolicy" {
		// Kyverno ClusterPolicy: only counts as an image-verification
		// policy if it actually contains a verifyImages rule.
		out, _ := yaml.Marshal(doc)
		if strings.Contains(strings.ToLower(string(out)), "verifyimages") {
			return true
		}
	}
	return false
}

func metadataName(doc map[string]any) string {
	meta, ok := doc["metadata"].(map[string]any)
	if !ok {
		return ""
	}
	name, _ := meta["name"].(string)
	return name
}

// extractImages walks the pod spec containers (and initContainers) for the
// given workload kind and returns every non-trivial image value.
func extractImages(doc map[string]any, kindLower string) []string {
	var podSpec map[string]any

	if kindLower == "pod" {
		podSpec, _ = doc["spec"].(map[string]any)
	} else {
		spec, _ := doc["spec"].(map[string]any)
		if spec == nil {
			return nil
		}
		template, _ := spec["template"].(map[string]any)
		if template == nil {
			return nil
		}
		podSpec, _ = template["spec"].(map[string]any)
	}
	if podSpec == nil {
		return nil
	}

	var images []string
	for _, key := range []string{"containers", "initContainers"} {
		list, _ := podSpec[key].([]any)
		for _, c := range list {
			cm, ok := c.(map[string]any)
			if !ok {
				continue
			}
			img, _ := cm["image"].(string)
			img = strings.TrimSpace(img)
			if trivialImages[img] {
				continue
			}
			if img != "" {
				images = append(images, img)
			}
		}
	}
	return images
}
