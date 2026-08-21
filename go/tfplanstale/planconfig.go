package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

// planJSON models the subset of the `terraform show -json <planfile>` schema
// that tfplanstale reads. This is the stable, documented JSON output format
// Terraform provides for external tooling
// (https://developer.hashicorp.com/terraform/internals/json-format).
type planJSON struct {
	Configuration struct {
		RootModule json.RawMessage `json:"root_module"`
	} `json:"configuration"`
}

// configModule mirrors the recursive shape of
// configuration.root_module / configuration.root_module.module_calls.*.module
// in the plan JSON schema. Only the fields relevant to hashing config intent
// are decoded; everything else in the plan JSON is ignored.
type configModule struct {
	Resources []struct {
		Address     string          `json:"address"`
		Mode        string          `json:"mode"`
		Type        string          `json:"type"`
		Name        string          `json:"name"`
		Expressions json.RawMessage `json:"expressions"`
	} `json:"resources"`
	ModuleCalls map[string]struct {
		Module configModule `json:"module"`
	} `json:"module_calls"`
}

// normalizedResource is the deterministic, sorted representation of one
// resource block extracted from the plan's configuration section that gets
// fed into the hash.
type normalizedResource struct {
	ModulePath  string          `json:"module_path"`
	Address     string          `json:"address"`
	Mode        string          `json:"mode"`
	Type        string          `json:"type"`
	Name        string          `json:"name"`
	Expressions json.RawMessage `json:"expressions"`
}

// ExtractPlanConfigHash parses the raw `terraform show -json` output and
// returns a deterministic sha256 hash of the plan's *configuration* block
// (configuration.root_module, recursing into module_calls).
//
// Why the configuration block and not the whole plan: the configuration
// section of the plan JSON reflects exactly what the .tf source files
// looked like at the moment `terraform plan` ran -- before provider
// defaults, computed values, or remote state data are merged in. It is
// the closest thing the plan JSON has to "a snapshot of the .tf source's
// intent", which is what we need to compare against a later hash of the
// actual .tf source.
func ExtractPlanConfigHash(rawPlanJSON []byte) (string, error) {
	var p planJSON
	if err := json.Unmarshal(rawPlanJSON, &p); err != nil {
		return "", fmt.Errorf("parse plan JSON: %w", err)
	}
	if len(p.Configuration.RootModule) == 0 {
		return "", fmt.Errorf("plan JSON has no configuration.root_module -- is this the output of `terraform show -json <planfile>`?")
	}

	var root configModule
	if err := json.Unmarshal(p.Configuration.RootModule, &root); err != nil {
		return "", fmt.Errorf("parse configuration.root_module: %w", err)
	}

	var resources []normalizedResource
	collectResources(root, "", &resources)

	sort.Slice(resources, func(i, j int) bool {
		return resources[i].ModulePath+"."+resources[i].Address < resources[j].ModulePath+"."+resources[j].Address
	})

	canonical, err := json.Marshal(resources)
	if err != nil {
		return "", fmt.Errorf("marshal normalized config: %w", err)
	}

	sum := sha256.Sum256(canonical)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func collectResources(m configModule, modulePath string, out *[]normalizedResource) {
	for _, r := range m.Resources {
		*out = append(*out, normalizedResource{
			ModulePath:  modulePath,
			Address:     r.Address,
			Mode:        r.Mode,
			Type:        r.Type,
			Name:        r.Name,
			Expressions: r.Expressions,
		})
	}

	// Recurse into module_calls in a deterministic (sorted) order so the
	// resulting resource slice -- and therefore the hash -- never depends
	// on Go's randomized map iteration order.
	names := make([]string, 0, len(m.ModuleCalls))
	for name := range m.ModuleCalls {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		child := m.ModuleCalls[name]
		childPath := name
		if modulePath != "" {
			childPath = modulePath + "." + name
		}
		collectResources(child.Module, childPath, out)
	}
}
