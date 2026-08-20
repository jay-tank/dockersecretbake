package main

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// Status is the lifecycle state of a feature flag as reported by whatever
// flag platform exported the state file.
type Status string

const (
	// FullyRolledOut means the flag is at 100% and always evaluates true.
	FullyRolledOut Status = "fully_rolled_out"
	// Killed means the flag is permanently at 0% and always evaluates false.
	Killed Status = "killed"
	// Active means the flag is still being gradually rolled out or is
	// actively toggled — flagstale never flags checks against it.
	Active Status = "active"
)

// FlagState is the decoded form of the flag-state export: a flat map of
// flag key to its current lifecycle status.
type FlagState map[string]Status

// ParseFlagState decodes a flag-state export. The format is a flat mapping
// of flag key to status string, either JSON or YAML — the YAML decoder
// accepts both, since JSON is a subset of YAML.
//
//	{"new-checkout": "fully_rolled_out", "legacy-cart": "killed"}
//
//	new-checkout: fully_rolled_out
//	legacy-cart: killed
//	dark-mode: active
func ParseFlagState(data []byte) (FlagState, error) {
	var raw map[string]string
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing flag state: %w", err)
	}

	state := make(FlagState, len(raw))
	for key, v := range raw {
		status := Status(v)
		switch status {
		case FullyRolledOut, Killed, Active:
			state[key] = status
		default:
			return nil, fmt.Errorf("parsing flag state: flag %q has unknown status %q (want fully_rolled_out, killed, or active)", key, v)
		}
	}
	return state, nil
}
