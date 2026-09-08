package main

import "encoding/json"

// DevContainer is the subset of devcontainer.json fields devcontainergap
// cares about. Every field is optional in the real spec, so all of these are
// pointers/omittable and absence is meaningful (e.g. no "remoteUser" at all
// is different from "remoteUser": "").
type DevContainer struct {
	Privileged        *bool             `json:"privileged"`
	Mounts            []json.RawMessage `json:"mounts"`
	RunArgs           []string          `json:"runArgs"`
	RemoteUser        string            `json:"remoteUser"`
	Build             *BuildConfig      `json:"build"`
	DockerFile        string            `json:"dockerFile"` // legacy top-level shorthand for build.dockerfile
	DockerComposeFile json.RawMessage   `json:"dockerComposeFile"`
}

// BuildConfig is the devcontainer.json "build" object.
type BuildConfig struct {
	Dockerfile string `json:"dockerfile"`
	Context    string `json:"context"`
}

// mountObj is the long-form object shape a "mounts" entry can take, per the
// Dev Container spec (as opposed to the short-form
// "source=...,target=...,type=bind" string shape).
type mountObj struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Type   string `json:"type"`
}

// dockerComposeFiles normalizes dockerComposeFile's two accepted JSON shapes
// (a single string, or an array of strings) into a slice.
func dockerComposeFiles(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		if single == "" {
			return nil
		}
		return []string{single}
	}
	var many []string
	if err := json.Unmarshal(raw, &many); err == nil {
		return many
	}
	return nil
}
