package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// ManifestVersion is the current sidecar manifest schema version.
const ManifestVersion = 1

// Manifest is the small sidecar metadata file tfplanstale writes at
// plan-generation time (`tfplanstale record`) and reads back at apply-time
// (`tfplanstale check`).
type Manifest struct {
	Version              int    `json:"version"`
	PlanFile             string `json:"plan_file"`
	TFDir                string `json:"tf_dir"`
	PlanConfigHash       string `json:"plan_config_hash"`
	TFSourceHashAtRecord string `json:"tf_source_hash_at_record"`
	RecordedAt           string `json:"recorded_at"`
}

// WriteManifest marshals m as indented JSON and writes it to path.
func WriteManifest(path string, m Manifest) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write manifest %q: %w", path, err)
	}
	return nil
}

// ReadManifest reads and parses a manifest file previously produced by
// WriteManifest / `tfplanstale record`.
func ReadManifest(path string) (Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("read manifest %q: %w", path, err)
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifest{}, fmt.Errorf("parse manifest %q: %w", path, err)
	}
	if m.Version == 0 || m.TFSourceHashAtRecord == "" {
		return Manifest{}, fmt.Errorf("manifest %q does not look like a tfplanstale manifest (missing version/hash fields)", path)
	}
	return m, nil
}

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}
