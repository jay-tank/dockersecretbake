# crdshift Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans (recommended for this plan — small, fast package, single-agent inline execution) or superpowers:subagent-driven-development. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build v0.1 of `crdshift`, a single static Go binary that reads a Kubernetes CRD manifest, diffs its declared schema versions pairwise, and flags unsafe migrations (field removed, newly-required field with no default, field type changed) as CI-gating blockers.

**Architecture:** Five files in pipeline order — `parse.go` (YAML → struct), `diff.go` (pure schema tree diff), `rules.go` (diff → domain-framed findings), `report.go` (findings → text/JSON + the per-version-pair orchestration), `main.go` (CLI, exits 1 on any blocker). All in `package main`, matching the single-binary pattern of the existing Go utility catalog.

**Tech Stack:** Go 1.23 (installed locally at `/home/jay/.local/go` for this environment — not in `PATH` by default, prefix commands with `export PATH=$PATH:/home/jay/.local/go/bin` or use the full binary path), `gopkg.in/yaml.v3` for YAML parsing (only external dependency), standard `testing` package with table-driven tests, `testdata/` fixture files.

---

## File Structure

```
packages/go/crdshift/
  go.mod
  go.sum
  LICENSE
  .gitignore
  README.md
  DETAILS.md
  parse.go
  parse_test.go
  diff.go
  diff_test.go
  rules.go
  rules_test.go
  report.go
  report_test.go
  main.go
  main_test.go
  testdata/
    minimal.yaml
    safe.yaml
    unsafe.yaml
  examples/
    README.md
    sample-crd.yaml
  docs/
    USAGE.md
  .github/
    workflows/
      ci.yml
```

---

### Task 1: Module scaffold + LICENSE + gitignore

**Files:**
- Create: `packages/go/crdshift/go.mod`
- Create: `packages/go/crdshift/LICENSE`
- Create: `packages/go/crdshift/.gitignore`

- [ ] **Step 1: Create the module**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
mkdir -p packages/go/crdshift
cd packages/go/crdshift
go mod init github.com/jay-tank/crdshift
go get gopkg.in/yaml.v3
```
Expected: creates `go.mod` (module `github.com/jay-tank/crdshift`, go 1.23) and `go.sum`, with `gopkg.in/yaml.v3` as a dependency.

- [ ] **Step 2: Write LICENSE**

Standard MIT license text, copyright line `Copyright (c) 2026 Jay`.

- [ ] **Step 3: Write .gitignore**

```
crdshift
/dist/
*.test
```

- [ ] **Step 4: Commit**

```bash
cd /home/jay/jay-stack/revamp/packages
git add packages/go/crdshift/go.mod packages/go/crdshift/go.sum packages/go/crdshift/LICENSE packages/go/crdshift/.gitignore
git commit -m "feat(crdshift): scaffold Go module"
```

---

### Task 2: Schema types + parser

**Files:**
- Create: `packages/go/crdshift/parse.go`
- Create: `packages/go/crdshift/testdata/minimal.yaml`
- Test: `packages/go/crdshift/parse_test.go`

- [ ] **Step 1: Write the testdata fixture**

Create `packages/go/crdshift/testdata/minimal.yaml`:

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.example.com
spec:
  versions:
    - name: v1
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                size:
                  type: integer
              required:
                - size
```

- [ ] **Step 2: Write the failing test**

Create `packages/go/crdshift/parse_test.go`:

```go
package main

import (
	"os"
	"testing"
)

func TestParseCRDManifest_extractsVersionsAndSchema(t *testing.T) {
	data, err := os.ReadFile("testdata/minimal.yaml")
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}

	manifest, err := ParseCRDManifest(data)
	if err != nil {
		t.Fatalf("ParseCRDManifest: %v", err)
	}

	if manifest.Metadata.Name != "widgets.example.com" {
		t.Errorf("Metadata.Name = %q, want %q", manifest.Metadata.Name, "widgets.example.com")
	}

	if len(manifest.Spec.Versions) != 1 {
		t.Fatalf("len(Versions) = %d, want 1", len(manifest.Spec.Versions))
	}

	v1 := manifest.Spec.Versions[0]
	if v1.Name != "v1" {
		t.Errorf("Versions[0].Name = %q, want %q", v1.Name, "v1")
	}

	schema := v1.Schema.OpenAPIV3Schema
	if schema == nil {
		t.Fatal("Versions[0].Schema.OpenAPIV3Schema is nil")
	}
	if schema.Type != "object" {
		t.Errorf("root schema Type = %q, want %q", schema.Type, "object")
	}

	specNode, ok := schema.Properties["spec"]
	if !ok {
		t.Fatal("root schema has no 'spec' property")
	}
	sizeNode, ok := specNode.Properties["size"]
	if !ok {
		t.Fatal("spec schema has no 'size' property")
	}
	if sizeNode.Type != "integer" {
		t.Errorf("spec.size Type = %q, want %q", sizeNode.Type, "integer")
	}
	if len(specNode.Required) != 1 || specNode.Required[0] != "size" {
		t.Errorf("spec.Required = %v, want [\"size\"]", specNode.Required)
	}
}

func TestParseCRDManifest_invalidYAML(t *testing.T) {
	_, err := ParseCRDManifest([]byte("not: [valid: yaml: at: all"))
	if err == nil {
		t.Fatal("expected an error for invalid YAML, got nil")
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go test ./... -run TestParseCRDManifest -v
```
Expected: FAIL — `undefined: ParseCRDManifest` (compile error, since `parse.go` doesn't exist yet).

- [ ] **Step 4: Write parse.go**

```go
package main

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// SchemaNode is a minimal representation of an OpenAPI v3 schema node —
// only the fields crdshift's rules actually need.
type SchemaNode struct {
	Type       string                 `yaml:"type"`
	Properties map[string]*SchemaNode `yaml:"properties"`
	Required   []string               `yaml:"required"`
	Default    interface{}            `yaml:"default"`
}

// CRDVersion is one entry in a CRD manifest's spec.versions[] list.
type CRDVersion struct {
	Name   string `yaml:"name"`
	Schema struct {
		OpenAPIV3Schema *SchemaNode `yaml:"openAPIV3Schema"`
	} `yaml:"schema"`
}

// CRDManifest is the subset of a CustomResourceDefinition manifest crdshift reads.
type CRDManifest struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name string `yaml:"name"`
	} `yaml:"metadata"`
	Spec struct {
		Versions []CRDVersion `yaml:"versions"`
	} `yaml:"spec"`
}

// ParseCRDManifest parses a CRD manifest YAML document into a CRDManifest.
func ParseCRDManifest(data []byte) (*CRDManifest, error) {
	var manifest CRDManifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parsing CRD manifest: %w", err)
	}
	return &manifest, nil
}
```

- [ ] **Step 5: Run test to verify it passes**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go test ./... -run TestParseCRDManifest -v
```
Expected: `PASS`, both tests green.

- [ ] **Step 6: Commit**

```bash
cd /home/jay/jay-stack/revamp/packages
git add packages/go/crdshift/parse.go packages/go/crdshift/parse_test.go packages/go/crdshift/testdata/minimal.yaml
git commit -m "feat(crdshift): add CRD manifest parser"
```

---

### Task 3: Schema differ

**Files:**
- Create: `packages/go/crdshift/diff.go`
- Test: `packages/go/crdshift/diff_test.go`

- [ ] **Step 1: Write the failing test**

Create `packages/go/crdshift/diff_test.go`:

```go
package main

import "testing"

func findChange(t *testing.T, changes []FieldChange, path string, kind ChangeKind) FieldChange {
	t.Helper()
	for _, c := range changes {
		if c.Path == path && c.Kind == kind {
			return c
		}
	}
	t.Fatalf("no change found for path %q kind %q in %+v", path, kind, changes)
	return FieldChange{}
}

func TestDiffSchemas_fieldRemoved(t *testing.T) {
	oldSchema := &SchemaNode{
		Type: "object",
		Properties: map[string]*SchemaNode{
			"color": {Type: "string"},
		},
	}
	newSchema := &SchemaNode{Type: "object", Properties: map[string]*SchemaNode{}}

	changes := DiffSchemas(oldSchema, newSchema)

	findChange(t, changes, "color", FieldRemoved)
}

func TestDiffSchemas_typeChanged(t *testing.T) {
	oldSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"size": {Type: "integer"}},
	}
	newSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"size": {Type: "string"}},
	}

	changes := DiffSchemas(oldSchema, newSchema)

	c := findChange(t, changes, "size", FieldTypeChanged)
	if c.OldType != "integer" || c.NewType != "string" {
		t.Errorf("got OldType=%q NewType=%q, want integer/string", c.OldType, c.NewType)
	}
}

func TestDiffSchemas_requiredAdded_noDefault(t *testing.T) {
	oldSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"replicas": {Type: "integer"}},
		Required:   []string{},
	}
	newSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"replicas": {Type: "integer"}},
		Required:   []string{"replicas"},
	}

	changes := DiffSchemas(oldSchema, newSchema)

	c := findChange(t, changes, "replicas", FieldRequiredAdded)
	if c.HasDefault {
		t.Error("HasDefault = true, want false (no default was set)")
	}
}

func TestDiffSchemas_requiredAdded_withDefault_stillReported(t *testing.T) {
	// DiffSchemas reports the raw fact; whether a default makes it "safe"
	// is a rules.go concern, not diff.go's.
	oldSchema := &SchemaNode{Type: "object", Required: []string{}}
	newSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"replicas": {Type: "integer", Default: 1}},
		Required:   []string{"replicas"},
	}

	changes := DiffSchemas(oldSchema, newSchema)

	c := findChange(t, changes, "replicas", FieldRequiredAdded)
	if !c.HasDefault {
		t.Error("HasDefault = false, want true (a default of 1 was set)")
	}
}

func TestDiffSchemas_nestedPathsUseDotNotation(t *testing.T) {
	oldSchema := &SchemaNode{
		Type: "object",
		Properties: map[string]*SchemaNode{
			"spec": {
				Type:       "object",
				Properties: map[string]*SchemaNode{"size": {Type: "integer"}},
			},
		},
	}
	newSchema := &SchemaNode{
		Type: "object",
		Properties: map[string]*SchemaNode{
			"spec": {
				Type:       "object",
				Properties: map[string]*SchemaNode{"size": {Type: "string"}},
			},
		},
	}

	changes := DiffSchemas(oldSchema, newSchema)

	findChange(t, changes, "spec.size", FieldTypeChanged)
}

func TestDiffSchemas_noChanges_producesNoFindings(t *testing.T) {
	oldSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"size": {Type: "integer"}},
		Required:   []string{"size"},
	}
	newSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"size": {Type: "integer"}},
		Required:   []string{"size"},
	}

	changes := DiffSchemas(oldSchema, newSchema)

	if len(changes) != 0 {
		t.Errorf("got %d changes, want 0: %+v", len(changes), changes)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go test ./... -run TestDiffSchemas -v
```
Expected: FAIL — `undefined: FieldChange` / `undefined: DiffSchemas` (compile error).

- [ ] **Step 3: Write diff.go**

```go
package main

// ChangeKind identifies the shape of a single field-level schema change.
type ChangeKind string

const (
	FieldAdded         ChangeKind = "added"
	FieldRemoved       ChangeKind = "removed"
	FieldTypeChanged   ChangeKind = "type-changed"
	FieldRequiredAdded ChangeKind = "required-added"
)

// FieldChange is one raw, domain-agnostic difference between two schema
// versions at a given field path. rules.go decides which of these are unsafe.
type FieldChange struct {
	Path       string
	Kind       ChangeKind
	OldType    string
	NewType    string
	HasDefault bool // only meaningful for FieldRequiredAdded
}

// DiffSchemas walks two schema trees and returns every field-level
// difference between them, with paths in dot notation (e.g. "spec.size").
func DiffSchemas(oldNode, newNode *SchemaNode) []FieldChange {
	var changes []FieldChange
	diffNode("", oldNode, newNode, &changes)
	return changes
}

func toSet(items []string) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, item := range items {
		set[item] = true
	}
	return set
}

func diffNode(path string, oldNode, newNode *SchemaNode, changes *[]FieldChange) {
	if oldNode == nil && newNode == nil {
		return
	}
	if oldNode == nil {
		*changes = append(*changes, FieldChange{Path: path, Kind: FieldAdded, NewType: newNode.Type})
		return
	}
	if newNode == nil {
		*changes = append(*changes, FieldChange{Path: path, Kind: FieldRemoved, OldType: oldNode.Type})
		return
	}
	if oldNode.Type != "" && newNode.Type != "" && oldNode.Type != newNode.Type {
		*changes = append(*changes, FieldChange{
			Path: path, Kind: FieldTypeChanged, OldType: oldNode.Type, NewType: newNode.Type,
		})
		return // a type change makes deeper comparison meaningless
	}

	oldRequired := toSet(oldNode.Required)
	newRequired := toSet(newNode.Required)

	allKeys := make(map[string]bool)
	for k := range oldNode.Properties {
		allKeys[k] = true
	}
	for k := range newNode.Properties {
		allKeys[k] = true
	}

	for key := range allKeys {
		childPath := key
		if path != "" {
			childPath = path + "." + key
		}
		var oldChild, newChild *SchemaNode
		if oldNode.Properties != nil {
			oldChild = oldNode.Properties[key]
		}
		if newNode.Properties != nil {
			newChild = newNode.Properties[key]
		}

		diffNode(childPath, oldChild, newChild, changes)

		if newRequired[key] && !oldRequired[key] {
			hasDefault := newChild != nil && newChild.Default != nil
			*changes = append(*changes, FieldChange{
				Path: childPath, Kind: FieldRequiredAdded, HasDefault: hasDefault,
			})
		}
	}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go test ./... -run TestDiffSchemas -v
```
Expected: `PASS`, all 6 tests green.

- [ ] **Step 5: Commit**

```bash
cd /home/jay/jay-stack/revamp/packages
git add packages/go/crdshift/diff.go packages/go/crdshift/diff_test.go
git commit -m "feat(crdshift): add schema tree differ"
```

---

### Task 4: Rules (CS001/CS002/CS003)

**Files:**
- Create: `packages/go/crdshift/rules.go`
- Test: `packages/go/crdshift/rules_test.go`

- [ ] **Step 1: Write the failing test**

Create `packages/go/crdshift/rules_test.go`:

```go
package main

import "testing"

func findFinding(t *testing.T, findings []Finding, code string) Finding {
	t.Helper()
	for _, f := range findings {
		if f.Code == code {
			return f
		}
	}
	t.Fatalf("no finding with code %q found in %+v", code, findings)
	return Finding{}
}

func TestApplyRules_CS001_fieldRemoved(t *testing.T) {
	changes := []FieldChange{{Path: "color", Kind: FieldRemoved, OldType: "string"}}

	findings := ApplyRules(changes, "v1", "v2")

	f := findFinding(t, findings, "CS001")
	if f.Severity != Blocker {
		t.Errorf("Severity = %q, want %q", f.Severity, Blocker)
	}
	if f.Path != "color" {
		t.Errorf("Path = %q, want %q", f.Path, "color")
	}
}

func TestApplyRules_CS002_requiredNoDefault(t *testing.T) {
	changes := []FieldChange{{Path: "replicas", Kind: FieldRequiredAdded, HasDefault: false}}

	findings := ApplyRules(changes, "v1", "v2")

	findFinding(t, findings, "CS002")
}

func TestApplyRules_CS002_requiredWithDefault_notFlagged(t *testing.T) {
	changes := []FieldChange{{Path: "replicas", Kind: FieldRequiredAdded, HasDefault: true}}

	findings := ApplyRules(changes, "v1", "v2")

	for _, f := range findings {
		if f.Code == "CS002" {
			t.Errorf("expected no CS002 finding when a default is set, got %+v", f)
		}
	}
}

func TestApplyRules_CS003_typeChanged(t *testing.T) {
	changes := []FieldChange{{Path: "size", Kind: FieldTypeChanged, OldType: "integer", NewType: "string"}}

	findings := ApplyRules(changes, "v1", "v2")

	findFinding(t, findings, "CS003")
}

func TestApplyRules_addedField_notFlagged(t *testing.T) {
	changes := []FieldChange{{Path: "color", Kind: FieldAdded, NewType: "string"}}

	findings := ApplyRules(changes, "v1", "v2")

	if len(findings) != 0 {
		t.Errorf("got %d findings for a plain optional field addition, want 0: %+v", len(findings), findings)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go test ./... -run TestApplyRules -v
```
Expected: FAIL — `undefined: Finding` / `undefined: ApplyRules` / `undefined: Blocker` (compile error).

- [ ] **Step 3: Write rules.go**

```go
package main

import "fmt"

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
)

// Finding is one unsafe-migration issue flagged between two CRD versions.
type Finding struct {
	Code        string
	Severity    Severity
	Message     string
	Path        string
	FromVersion string
	ToVersion   string
}

// ApplyRules interprets raw FieldChanges through crdshift's three v0.1
// safety rules and returns the resulting Findings. All three are blockers:
// there's no safe middle ground for a change that breaks objects already
// persisted under the older schema version.
func ApplyRules(changes []FieldChange, fromVersion, toVersion string) []Finding {
	var findings []Finding

	for _, c := range changes {
		switch c.Kind {
		case FieldRemoved:
			findings = append(findings, Finding{
				Code:        "CS001",
				Severity:    Blocker,
				Path:        c.Path,
				FromVersion: fromVersion,
				ToVersion:   toVersion,
				Message: fmt.Sprintf(
					"Field '%s' removed in version '%s' — objects already stored under version '%s' will be missing this field.",
					c.Path, toVersion, fromVersion,
				),
			})

		case FieldRequiredAdded:
			if !c.HasDefault {
				findings = append(findings, Finding{
					Code:        "CS002",
					Severity:    Blocker,
					Path:        c.Path,
					FromVersion: fromVersion,
					ToVersion:   toVersion,
					Message: fmt.Sprintf(
						"Field '%s' is newly required in version '%s' with no default — existing objects stored under version '%s' lack it and will fail validation.",
						c.Path, toVersion, fromVersion,
					),
				})
			}

		case FieldTypeChanged:
			findings = append(findings, Finding{
				Code:        "CS003",
				Severity:    Blocker,
				Path:        c.Path,
				FromVersion: fromVersion,
				ToVersion:   toVersion,
				Message: fmt.Sprintf(
					"Field '%s' changed type from '%s' to '%s' between version '%s' and '%s' — existing stored values won't parse under the new type.",
					c.Path, c.OldType, c.NewType, fromVersion, toVersion,
				),
			})

		case FieldAdded:
			// A plain optional field addition is always safe — no finding.
		}
	}

	return findings
}
```

- [ ] **Step 4: Run test to verify it passes**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go test ./... -run TestApplyRules -v
```
Expected: `PASS`, all 5 tests green.

- [ ] **Step 5: Commit**

```bash
cd /home/jay/jay-stack/revamp/packages
git add packages/go/crdshift/rules.go packages/go/crdshift/rules_test.go
git commit -m "feat(crdshift): add CS001/CS002/CS003 detection rules"
```

---

### Task 5: Report (orchestration + rendering)

**Files:**
- Create: `packages/go/crdshift/report.go`
- Test: `packages/go/crdshift/report_test.go`

- [ ] **Step 1: Write the failing test**

Create `packages/go/crdshift/report_test.go`:

```go
package main

import (
	"strings"
	"testing"
)

func TestCheckManifest_walksConsecutiveVersionPairs(t *testing.T) {
	manifest := &CRDManifest{}
	manifest.Spec.Versions = []CRDVersion{
		{Name: "v1"},
		{Name: "v2"},
		{Name: "v3"},
	}
	manifest.Spec.Versions[0].Schema.OpenAPIV3Schema = &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"a": {Type: "integer"}},
	}
	manifest.Spec.Versions[1].Schema.OpenAPIV3Schema = &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"a": {Type: "string"}}, // v1->v2: type change
	}
	manifest.Spec.Versions[2].Schema.OpenAPIV3Schema = &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{}, // v2->v3: field removed
	}

	findings := CheckManifest(manifest)

	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
	}
	codes := map[string]bool{findings[0].Code: true, findings[1].Code: true}
	if !codes["CS003"] || !codes["CS001"] {
		t.Errorf("expected both CS001 and CS003, got %+v", findings)
	}
}

func TestCheckManifest_singleVersion_noFindings(t *testing.T) {
	manifest := &CRDManifest{}
	manifest.Spec.Versions = []CRDVersion{{Name: "v1"}}
	manifest.Spec.Versions[0].Schema.OpenAPIV3Schema = &SchemaNode{Type: "object"}

	findings := CheckManifest(manifest)

	if len(findings) != 0 {
		t.Errorf("got %d findings for a single version, want 0", len(findings))
	}
}

func TestRenderText_includesCodeAndMessage(t *testing.T) {
	findings := []Finding{
		{Code: "CS001", Severity: Blocker, Path: "color", FromVersion: "v1", ToVersion: "v2", Message: "Field 'color' removed"},
	}

	out := RenderText(findings)

	if !strings.Contains(out, "CS001") {
		t.Errorf("output missing finding code: %q", out)
	}
	if !strings.Contains(out, "Field 'color' removed") {
		t.Errorf("output missing message: %q", out)
	}
}

func TestRenderText_noFindings(t *testing.T) {
	out := RenderText(nil)
	if !strings.Contains(strings.ToLower(out), "no unsafe") {
		t.Errorf("expected a clean-bill-of-health message, got: %q", out)
	}
}

func TestRenderJSON_roundTrips(t *testing.T) {
	findings := []Finding{
		{Code: "CS003", Severity: Blocker, Path: "size", FromVersion: "v1", ToVersion: "v2", Message: "type changed"},
	}

	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if !strings.Contains(out, `"code": "CS003"`) && !strings.Contains(out, `"code":"CS003"`) {
		t.Errorf("JSON output missing code field: %s", out)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go test ./... -run 'TestCheckManifest|TestRenderText|TestRenderJSON' -v
```
Expected: FAIL — `undefined: CheckManifest` / `undefined: RenderText` / `undefined: RenderJSON` (compile error).

- [ ] **Step 3: Write report.go**

```go
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// CheckManifest diffs every consecutive pair of declared schema versions in
// a CRD manifest and returns every unsafe-migration Finding across all pairs.
func CheckManifest(manifest *CRDManifest) []Finding {
	var all []Finding
	versions := manifest.Spec.Versions

	for i := 0; i+1 < len(versions); i++ {
		from := versions[i]
		to := versions[i+1]
		changes := DiffSchemas(from.Schema.OpenAPIV3Schema, to.Schema.OpenAPIV3Schema)
		all = append(all, ApplyRules(changes, from.Name, to.Name)...)
	}

	return all
}

// RenderText formats findings for a human reading a terminal.
func RenderText(findings []Finding) string {
	if len(findings) == 0 {
		return "No unsafe schema migrations found."
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Found %d unsafe migration(s):\n\n", len(findings))
	for _, f := range findings {
		fmt.Fprintf(&b, "  [%s] (%s -> %s) %s\n", f.Code, f.FromVersion, f.ToVersion, f.Message)
	}
	return b.String()
}

// RenderJSON formats findings as an indented JSON array for CI/tooling use.
func RenderJSON(findings []Finding) (string, error) {
	if findings == nil {
		findings = []Finding{}
	}
	out, err := json.MarshalIndent(findings, "", "  ")
	if err != nil {
		return "", fmt.Errorf("rendering findings as JSON: %w", err)
	}
	return string(out), nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go test ./... -run 'TestCheckManifest|TestRenderText|TestRenderJSON' -v
```
Expected: `PASS`, all 5 tests green. Note: `Finding`'s JSON field names come from Go's default marshaling (capitalized field names, e.g. `"Code"` not `"code"`) unless struct tags are added — the test above uses a loose `Contains` check on both cases to tolerate this; if it fails on casing, add `json:"code"` etc. struct tags to `Finding` in `rules.go` and re-run.

- [ ] **Step 5: Commit**

```bash
cd /home/jay/jay-stack/revamp/packages
git add packages/go/crdshift/report.go packages/go/crdshift/report_test.go
git commit -m "feat(crdshift): add report orchestration and text/JSON rendering"
```

---

### Task 6: CLI

**Files:**
- Create: `packages/go/crdshift/main.go`
- Create: `packages/go/crdshift/testdata/safe.yaml`
- Create: `packages/go/crdshift/testdata/unsafe.yaml`
- Test: `packages/go/crdshift/main_test.go`

- [ ] **Step 1: Write the testdata fixtures**

Create `packages/go/crdshift/testdata/safe.yaml`:

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.example.com
spec:
  versions:
    - name: v1
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                size:
                  type: integer
              required:
                - size
    - name: v2
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                size:
                  type: integer
                color:
                  type: string
              required:
                - size
```

Create `packages/go/crdshift/testdata/unsafe.yaml`:

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.example.com
spec:
  versions:
    - name: v1
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                size:
                  type: integer
                color:
                  type: string
              required:
                - size
    - name: v2
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                size:
                  type: string
                replicas:
                  type: integer
              required:
                - size
                - replicas
```

`unsafe.yaml`'s v1→v2 bump exercises all three rules at once: `color` is removed (CS001), `replicas` is newly required with no default (CS002), and `size` changes type from integer to string (CS003).

- [ ] **Step 2: Write the failing test**

Create `packages/go/crdshift/main_test.go`:

```go
package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_safeManifest_exitsZero(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"check", "testdata/safe.yaml"}, &stdout, &stderr)

	if code != 0 {
		t.Errorf("exit code = %d, want 0; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "No unsafe") {
		t.Errorf("stdout = %q, want a clean-bill-of-health message", stdout.String())
	}
}

func TestRun_unsafeManifest_exitsOneAndListsAllThreeCodes(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"check", "testdata/unsafe.yaml"}, &stdout, &stderr)

	if code != 1 {
		t.Errorf("exit code = %d, want 1; stderr: %s", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{"CS001", "CS002", "CS003"} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout missing %s: %s", want, out)
		}
	}
}

func TestRun_unsafeManifest_jsonFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"check", "testdata/unsafe.yaml", "--json"}, &stdout, &stderr)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "CS001") || !strings.HasPrefix(strings.TrimSpace(stdout.String()), "[") {
		t.Errorf("expected JSON array output containing CS001, got: %s", stdout.String())
	}
}

func TestRun_missingFile_exitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"check", "testdata/does-not-exist.yaml"}, &stdout, &stderr)

	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}

func TestRun_missingArgs_exitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{}, &stdout, &stderr)

	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go test ./... -run TestRun -v
```
Expected: FAIL — `undefined: run` (compile error).

- [ ] **Step 4: Write main.go**

```go
package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprintln(stderr, "usage: crdshift check <manifest.yaml> [--json]")
		return 2
	}

	path := args[1]
	jsonOut := false
	for _, a := range args[2:] {
		if a == "--json" {
			jsonOut = true
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	manifest, err := ParseCRDManifest(data)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	findings := CheckManifest(manifest)

	if jsonOut {
		out, err := RenderJSON(findings)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, out)
	} else {
		fmt.Fprint(stdout, RenderText(findings))
	}

	for _, f := range findings {
		if f.Severity == Blocker {
			return 1
		}
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
```

- [ ] **Step 5: Run test to verify it passes**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go test ./... -run TestRun -v
```
Expected: `PASS`, all 5 tests green. If `TestRun_safeManifest_exitsZero` fails on the "No unsafe" substring check because `RenderText`'s output doesn't end with a newline before JSON mode concerns — that's fine, `RenderText` already returns `"No unsafe schema migrations found."` verbatim, so this should pass as written.

- [ ] **Step 6: Run the full test suite**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go test ./... -v
```
Expected: every test across all 5 files passes (parse, diff, rules, report, main).

- [ ] **Step 7: Commit**

```bash
cd /home/jay/jay-stack/revamp/packages
git add packages/go/crdshift/main.go packages/go/crdshift/main_test.go packages/go/crdshift/testdata/safe.yaml packages/go/crdshift/testdata/unsafe.yaml
git commit -m "feat(crdshift): add CLI entry point"
```

---

### Task 7: Build verification (single static binary)

**Files:** none created — verification only.

- [ ] **Step 1: Build the binary and confirm it's statically linked**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
CGO_ENABLED=0 go build -o crdshift .
file crdshift
```
Expected: `file` reports a statically linked ELF executable (no dynamic dependencies) — matches the "single static binary" convention of the existing Go utility catalog.

- [ ] **Step 2: Run the built binary end-to-end against both fixtures**

Run:
```bash
./crdshift check testdata/safe.yaml
echo "exit code: $?"
./crdshift check testdata/unsafe.yaml
echo "exit code: $?"
./crdshift check testdata/unsafe.yaml --json
```
Expected: first command prints "No unsafe schema migrations found." and exit code 0; second prints all three findings (CS001/CS002/CS003) and exit code 1; third prints the same findings as a JSON array.

- [ ] **Step 3: Clean up the local binary (don't commit it — it's gitignored)**

Run: `rm crdshift`

---

### Task 8: Examples, docs, README, DETAILS

**Files:**
- Create: `packages/go/crdshift/examples/README.md`
- Create: `packages/go/crdshift/examples/sample-crd.yaml`
- Create: `packages/go/crdshift/docs/USAGE.md`
- Create: `packages/go/crdshift/README.md`
- Create: `packages/go/crdshift/DETAILS.md`

- [ ] **Step 1: Write examples/sample-crd.yaml**

Copy the same content as `testdata/unsafe.yaml` (Task 6, Step 1) — a realistic sample a first-time user can run immediately:

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.example.com
spec:
  versions:
    - name: v1
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                size:
                  type: integer
                color:
                  type: string
              required:
                - size
    - name: v2
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                size:
                  type: string
                replicas:
                  type: integer
              required:
                - size
                - replicas
```

- [ ] **Step 2: Write examples/README.md**

```markdown
# crdshift examples

- `sample-crd.yaml` — a CRD manifest whose v1→v2 bump exercises all three
  v0.1 checks at once (a removed field, a newly-required field with no
  default, and a field type change). Try it immediately:

  ```bash
  crdshift check examples/sample-crd.yaml
  ```

  Expect exit code 1 and three findings (CS001, CS002, CS003).
```

- [ ] **Step 3: Write docs/USAGE.md**

```markdown
# crdshift — Usage Reference

## Installation

```bash
go install github.com/jay-tank/crdshift@latest
```

Or download a prebuilt binary from the GitHub Releases page once available.

## CLI

```bash
crdshift check <manifest.yaml> [--json]
```

- `<manifest.yaml>` — a Kubernetes CRD manifest declaring 2 or more entries
  under `spec.versions[]`, each with its own `schema.openAPIV3Schema`.
- `--json` — emit findings as a JSON array instead of human-readable text.

## Exit codes

- `0` — no unsafe migrations found.
- `1` — at least one blocker finding (CS001/CS002/CS003) was found. Use this
  in CI to gate a CRD version bump before it ships.
- `2` — usage error (bad arguments, file not found, invalid YAML).

## Detection rules (v0.1)

| Code | Rule | Why it's unsafe |
|---|---|---|
| CS001 | A field present in an older declared version is absent in a newer one | Objects already stored under the old version lose that field's data. |
| CS002 | A field is newly `required` in a newer version with no `default` | Objects stored under the old version won't have this field and will fail validation. |
| CS003 | A field exists in both versions at the same path but its `type` differs | Values already stored under the old type won't parse under the new schema. |

## What v0.1 does NOT check (by design)

- Fuzzy field-rename detection (planned for v0.2).
- Whether a Go conversion webhook (`conversion.Hub`/`Convertible`) actually
  handles a flagged change correctly — crdshift only reads the CRD manifest,
  never Go source or a live cluster.
- Any concern outside schema-evolution safety (RBAC, webhook TLS, admission
  policy, etc.).
```

- [ ] **Step 4: Write README.md**

```markdown
# crdshift

[![CI](https://github.com/jay-tank/crdshift/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/crdshift/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/jay-tank/crdshift.svg)](https://pkg.go.dev/github.com/jay-tank/crdshift)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Statically checks a Kubernetes CRD manifest's declared schema versions for
unsafe migrations — **before** a version bump ships and breaks objects
already persisted in etcd.

No dedicated open-source tool does this today: schema-validation tools
(kubeconform, chart-testing) and operator scaffolding (operator-sdk,
kubebuilder) don't check *this* — whether a CRD's own version-to-version
schema evolution is safe for already-stored objects.

## Quick start

```bash
go install github.com/jay-tank/crdshift@latest
crdshift check examples/sample-crd.yaml
```

```
Found 3 unsafe migration(s):

  [CS001] (v1 -> v2) Field 'spec.color' removed in version 'v2' — objects already stored under version 'v1' will be missing this field.
  [CS002] (v1 -> v2) Field 'spec.replicas' is newly required in version 'v2' with no default — existing objects stored under version 'v1' lack it and will fail validation.
  [CS003] (v1 -> v2) Field 'spec.size' changed type from 'integer' to 'string' between version 'v1' and 'v2' — existing stored values won't parse under the new type.
```

Exit code `1` on any finding — wire it into CI right before a CRD manifest
gets applied.

## v0.1 scope

- Three deterministic checks: field removed, newly-required field with no
  default, field type changed — all treated as blockers.
- Reads CRD manifest YAML only — no live cluster, no etcd, no Go
  conversion-webhook source parsing.
- Not yet covered: fuzzy field-rename detection (v0.2).

See [DETAILS.md](DETAILS.md) for the full design and
[docs/USAGE.md](docs/USAGE.md) for the complete CLI/exit-code reference.

## License

MIT
```

- [ ] **Step 5: Write DETAILS.md**

```markdown
# crdshift — Design Details

## Why this exists

Kubernetes CRDs declare multiple API versions, each with its own OpenAPI
schema. Existing tooling (kubeconform, chart-testing, operator-sdk,
kubebuilder) validates schema structure or scaffolds operator code, but none
of it statically flags whether a CRD's version-to-version schema evolution
is safe for objects *already persisted* under an older version. Verified via
research at design time — no dedicated OSS tool does this.

## Architecture — five files, pipeline order

1. **`parse.go`** — reads a CRD manifest YAML into a `CRDManifest` struct
   (`spec.versions[]`, each with its `openAPIV3Schema`). Pure parsing.
2. **`diff.go`** — walks two schema trees field-by-field (recursing through
   nested `properties`), producing a flat, domain-agnostic list of
   `FieldChange`s: added, removed, type-changed, required-added.
3. **`rules.go`** — the three v0.1 rules (CS001/CS002/CS003), each
   interpreting the differ's raw output through Kubernetes CRD storage
   semantics — this is where the actual differentiator lives, not in the
   diffing mechanism itself.
4. **`report.go`** — orchestrates diffing every consecutive declared version
   pair in a manifest, and renders findings as text or JSON.
5. **`main.go`** — CLI entry point (`crdshift check <manifest.yaml>
   [--json]`), exits 1 on any blocker finding.

## Differentiator vs. a generic schema-diff tool

A generic OpenAPI/JSON-schema diff tool reports structural differences with
equal weight and no domain framing. `crdshift` is opinionated specifically
about what a schema change means for objects *already stored* under an
older CRD version — every finding is phrased in terms of what breaks for
existing data, not just "here's a diff."

## Testing

Pure-function unit tests for `parse.go`/`diff.go`/`rules.go`/`report.go`
using Go's standard `testing` package and `testdata/` fixtures — no cluster,
no network. `main.go`'s `run()` function is tested directly (not via
subprocess) against fixture manifests, asserting both output content and
exit codes.

## Explicitly out of scope for v0.1

- Fuzzy field-rename detection (a field disappears and a similar one
  appears) — a genuine heuristic with real false-positive risk, deferred to
  v0.2 rather than diluting a v0.1 built on deterministic checks.
- Parsing or verifying actual Go conversion-webhook source
  (`conversion.Hub`/`Convertible` implementations).
- Any live-cluster or etcd introspection.
```

- [ ] **Step 6: Commit**

```bash
cd /home/jay/jay-stack/revamp/packages
git add packages/go/crdshift/examples/ packages/go/crdshift/docs/ packages/go/crdshift/README.md packages/go/crdshift/DETAILS.md
git commit -m "docs(crdshift): add README, DETAILS, usage reference, and examples"
```

---

### Task 9: CI workflow

**Files:**
- Create: `packages/go/crdshift/.github/workflows/ci.yml`

- [ ] **Step 1: Write .github/workflows/ci.yml**

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.23"
      - name: Run tests
        run: go test ./... -v
      - name: Build (verify static binary compiles)
        run: CGO_ENABLED=0 go build -o crdshift .
```

- [ ] **Step 2: Commit**

```bash
cd /home/jay/jay-stack/revamp/packages
git add packages/go/crdshift/.github/workflows/ci.yml
git commit -m "ci(crdshift): add GitHub Actions test workflow"
```

---

### Task 10: Final full-suite verification

**Files:** none — verification only.

- [ ] **Step 1: Run the complete test suite one more time from a clean state**

Run:
```bash
export PATH=$PATH:/home/jay/.local/go/bin
cd packages/go/crdshift
go vet ./...
go test ./... -v
```
Expected: `go vet` reports nothing, all tests across all 5 test files pass.

- [ ] **Step 2: Rebuild and re-run the end-to-end CLI checks**

Run:
```bash
CGO_ENABLED=0 go build -o crdshift .
./crdshift check testdata/safe.yaml; echo "exit: $?"
./crdshift check testdata/unsafe.yaml; echo "exit: $?"
rm crdshift
```
Expected: exit 0 for `safe.yaml`, exit 1 for `unsafe.yaml` with all three finding codes present.

- [ ] **Step 3: Final commit checkpoint**

```bash
cd /home/jay/jay-stack/revamp/packages
git add -A
git commit -m "chore(crdshift): v0.1 complete — ready for push/publish review" --allow-empty
```

(This is a checkpoint, not a publish step — pushing to GitHub and any Go-module tagging is a separate step requiring Jay's involvement per standing project rules, same as disputeguard.)

---

## Self-Review Notes

- **Spec coverage:** parser (Task 2), differ (Task 3), the three CS001/CS002/CS003 rules as blockers (Task 4), report orchestration + text/JSON rendering (Task 5), CLI with exit codes 0/1/2 (Task 6), static-binary verification (Task 7), examples/docs/README/DETAILS (Task 8), CI (Task 9) — every spec section has a corresponding task.
- **Placeholder scan:** no TBDs; every code step contains complete, runnable Go code.
- **Type consistency:** `SchemaNode`, `CRDVersion`, `CRDManifest` (Task 2), `FieldChange`/`ChangeKind` (Task 3), `Finding`/`Severity`/`ApplyRules` (Task 4), `CheckManifest`/`RenderText`/`RenderJSON` (Task 5), `run()` (Task 6) are each defined once and referenced identically by name in every later task.
- **Scope:** single cohesive package, no decomposition needed.
- **Environment note:** Go is not preinstalled in this environment — it was installed locally at `/home/jay/.local/go` (no root needed) as part of this planning session. Every command in this plan assumes `export PATH=$PATH:/home/jay/.local/go/bin` has been run in the current shell first.
