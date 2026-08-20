package main

import (
	"fmt"
	"sort"
)

// Severity of a single finding.
type Severity string

const (
	SeverityBlocker Severity = "blocker"
	SeverityWarn    Severity = "warn"
	SeverityInfo    Severity = "info"
)

// Rule codes.
const (
	RuleDrifted  = "DRIFT001" // declared and live both exist, fields differ
	RuleMissing  = "DRIFT002" // declared but absent from live cluster
	RuleOrphaned = "DRIFT003" // live but not declared anywhere in desired set
)

// FieldChange describes one leaf-level field difference between desired and live.
type FieldChange struct {
	Path    string      `json:"path"`
	Desired interface{} `json:"desired"`
	Live    interface{} `json:"live"`
}

// Finding is one reported drift for a single resource.
type Finding struct {
	Rule      string
	Severity  Severity
	Key       string
	Kind      string
	Namespace string
	Name      string
	Source    string // desired-manifest file path, when applicable
	Changes   []FieldChange
	Message   string
}

// Options controls which rules run.
type Options struct {
	// Strict also reports DRIFT003 (orphaned/unmanaged live resources).
	Strict bool
}

// Compare matches desired and live resources by identity (apiVersion/kind/
// namespace/name) and returns findings for drifted, missing, and (if
// opts.Strict) orphaned resources. Output is sorted by Key for determinism.
func Compare(desired, live []Resource, opts Options) []Finding {
	desiredByKey := indexByKey(desired)
	liveByKey := indexByKey(live)

	var findings []Finding

	for key, d := range desiredByKey {
		l, ok := liveByKey[key]
		if !ok {
			findings = append(findings, Finding{
				Rule:      RuleMissing,
				Severity:  SeverityWarn,
				Key:       key,
				Kind:      d.Kind,
				Namespace: d.Namespace,
				Name:      d.Name,
				Source:    d.Source,
				Message:   "declared in desired state but not found in live cluster",
			})
			continue
		}
		changes := diffValues("", d.Data, l.Data)
		if len(changes) > 0 {
			findings = append(findings, Finding{
				Rule:      RuleDrifted,
				Severity:  SeverityBlocker,
				Key:       key,
				Kind:      d.Kind,
				Namespace: d.Namespace,
				Name:      d.Name,
				Source:    d.Source,
				Changes:   changes,
				Message:   fmt.Sprintf("%d field(s) differ from desired state", len(changes)),
			})
		}
	}

	if opts.Strict {
		for key, l := range liveByKey {
			if _, ok := desiredByKey[key]; !ok {
				findings = append(findings, Finding{
					Rule:      RuleOrphaned,
					Severity:  SeverityInfo,
					Key:       key,
					Kind:      l.Kind,
					Namespace: l.Namespace,
					Name:      l.Name,
					Message:   "present in live cluster but not declared in desired state",
				})
			}
		}
	}

	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Key != findings[j].Key {
			return findings[i].Key < findings[j].Key
		}
		return findings[i].Rule < findings[j].Rule
	})
	return findings
}

func indexByKey(rs []Resource) map[string]Resource {
	out := make(map[string]Resource, len(rs))
	for _, r := range rs {
		out[r.Key()] = r
	}
	return out
}

// diffValues walks desired and live in lockstep, returning a sorted list of
// leaf-level field changes. Map keys present only on the live side are
// ignored (cluster admission controllers/defaulting inject fields desired
// manifests never mention — that is not drift). A key present in desired but
// absent in live, or with a differing scalar/slice, is drift.
func diffValues(path string, desired, live interface{}) []FieldChange {
	var out []FieldChange

	dm, dIsMap := desired.(map[string]interface{})
	lm, lIsMap := live.(map[string]interface{})
	if dIsMap && lIsMap {
		keys := make([]string, 0, len(dm))
		for k := range dm {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			childPath := k
			if path != "" {
				childPath = path + "." + k
			}
			lv, ok := lm[k]
			if !ok {
				out = append(out, FieldChange{Path: childPath, Desired: dm[k], Live: nil})
				continue
			}
			out = append(out, diffValues(childPath, dm[k], lv)...)
		}
		return out
	}

	if !deepEqual(desired, live) {
		out = append(out, FieldChange{Path: path, Desired: desired, Live: live})
	}
	return out
}

func deepEqual(a, b interface{}) bool {
	return fmt.Sprint(a) == fmt.Sprint(b) && sameShape(a, b)
}

// sameShape guards against fmt.Sprint coincidentally matching across
// different underlying types (e.g. nil map vs nil slice) by requiring a
// structural comparison for composite types.
func sameShape(a, b interface{}) bool {
	as, aIsSlice := a.([]interface{})
	bs, bIsSlice := b.([]interface{})
	if aIsSlice != bIsSlice {
		return false
	}
	if aIsSlice {
		if len(as) != len(bs) {
			return false
		}
		for i := range as {
			if !deepEqual(as[i], bs[i]) {
				return false
			}
		}
		return true
	}
	am, aIsMap := a.(map[string]interface{})
	bm, bIsMap := b.(map[string]interface{})
	if aIsMap != bIsMap {
		return false
	}
	if aIsMap {
		if len(am) != len(bm) {
			return false
		}
		for k, v := range am {
			bv, ok := bm[k]
			if !ok || !deepEqual(v, bv) {
				return false
			}
		}
		return true
	}
	return true
}
