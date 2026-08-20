package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Resource is a single Kubernetes-style manifest, keyed by its identity.
type Resource struct {
	APIVersion string
	Kind       string
	Namespace  string
	Name       string
	Source     string // file path this manifest came from
	Data       map[string]interface{}
}

// Key returns the stable identity used to match desired vs live resources.
func (r Resource) Key() string {
	ns := r.Namespace
	if ns == "" {
		ns = "-"
	}
	return fmt.Sprintf("%s/%s/%s/%s", r.APIVersion, r.Kind, ns, r.Name)
}

// noiseFields are stripped from metadata before comparison: server-generated
// or GitOps-tooling bookkeeping fields that are never part of "desired" intent.
var noiseMetadataFields = map[string]bool{
	"resourceVersion":   true,
	"uid":               true,
	"generation":        true,
	"creationTimestamp": true,
	"managedFields":     true,
	"selfLink":          true,
	"finalizers":        true,
}

// noiseAnnotationPrefixes are annotation keys/prefixes stripped from comparison.
var noiseAnnotationPrefixes = []string{
	"kubectl.kubernetes.io/last-applied-configuration",
	"argocd.argoproj.io/",
	"fluxcd.io/",
	"kustomize.toolkit.fluxcd.io/",
}

// LoadDir reads every .yaml/.yml file in dir (recursively), splitting
// multi-document files, and returns the parsed Resources. "status" is always
// dropped since it is never part of desired state and never authoritative
// for live-cluster drift detection at the spec level.
func LoadDir(dir string) ([]Resource, error) {
	var out []Resource
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".yaml" && ext != ".yml" {
			return nil
		}
		raw, ferr := os.ReadFile(path)
		if ferr != nil {
			return ferr
		}
		res, perr := parseDocs(raw, path)
		if perr != nil {
			return fmt.Errorf("%s: %w", path, perr)
		}
		out = append(out, res...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func parseDocs(raw []byte, source string) ([]Resource, error) {
	dec := yaml.NewDecoder(strings.NewReader(string(raw)))
	var out []Resource
	for {
		var doc map[string]interface{}
		if err := dec.Decode(&doc); err != nil {
			if err.Error() == "EOF" {
				break
			}
			// gopkg.in/yaml.v3 returns io.EOF sentinel; compare directly too.
			if isEOF(err) {
				break
			}
			return nil, err
		}
		if len(doc) == 0 {
			continue
		}
		kind, _ := doc["kind"].(string)
		if kind == "" {
			continue // not a Kubernetes-shaped document; skip (e.g. Kustomization files)
		}
		apiVersion, _ := doc["apiVersion"].(string)
		meta, _ := doc["metadata"].(map[string]interface{})
		name, _ := meta["name"].(string)
		namespace, _ := meta["namespace"].(string)

		cleaned := cleanDoc(doc)
		out = append(out, Resource{
			APIVersion: apiVersion,
			Kind:       kind,
			Namespace:  namespace,
			Name:       name,
			Source:     source,
			Data:       cleaned,
		})
	}
	return out, nil
}

func isEOF(err error) bool {
	return err.Error() == "EOF"
}

// cleanDoc returns a deep copy of doc with noise fields removed, so that
// desired-vs-live comparison only sees fields that reflect real intent.
func cleanDoc(doc map[string]interface{}) map[string]interface{} {
	out := deepCopyMap(doc)
	delete(out, "status")
	delete(out, "apiVersion")
	delete(out, "kind")

	if meta, ok := out["metadata"].(map[string]interface{}); ok {
		for f := range noiseMetadataFields {
			delete(meta, f)
		}
		if ann, ok := meta["annotations"].(map[string]interface{}); ok {
			for k := range ann {
				if hasNoisePrefix(k) {
					delete(ann, k)
				}
			}
			if len(ann) == 0 {
				delete(meta, "annotations")
			}
		}
	}
	return out
}

func hasNoisePrefix(key string) bool {
	for _, p := range noiseAnnotationPrefixes {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}

func deepCopyMap(m map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(m))
	for k, v := range m {
		out[k] = deepCopyValue(v)
	}
	return out
}

func deepCopyValue(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		return deepCopyMap(t)
	case []interface{}:
		out := make([]interface{}, len(t))
		for i, e := range t {
			out[i] = deepCopyValue(e)
		}
		return out
	default:
		return t
	}
}
