package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one insecure-default flagged in a devcontainer.json (or a
// Dockerfile/compose file it references).
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	File     string   `json:"file"`
	Line     int      `json:"line,omitempty"`
}

var (
	privilegedLinePattern = regexp.MustCompile(`(?i)"privileged"\s*:\s*true`)
	dockerSockPattern     = regexp.MustCompile(`(?i)/var/run/docker\.sock`)
	remoteUserLinePattern = regexp.MustCompile(`(?i)"remoteUser"\s*:`)
)

// dangerousCaps are specific Linux capabilities that grant broad,
// container-escape-adjacent power and are unlikely to be needed by a dev
// container's ordinary tooling. This list is deliberately short and
// well-known rather than exhaustive — see DETAILS.md.
var dangerousCaps = []string{"SYS_ADMIN", "SYS_PTRACE"}

// findFirstLine returns the 1-based line number of the first line in raw
// matching pat, or 0 if none matches.
func findFirstLine(raw []byte, pat *regexp.Regexp) int {
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		if pat.MatchString(scanner.Text()) {
			return lineNum
		}
	}
	return 0
}

// findLinesContaining returns every 1-based line number containing needle
// (case-insensitive).
func findLinesContaining(raw []byte, needle string) []int {
	var lines []int
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	lineNum := 0
	needle = strings.ToLower(needle)
	for scanner.Scan() {
		lineNum++
		if strings.Contains(strings.ToLower(scanner.Text()), needle) {
			lines = append(lines, lineNum)
		}
	}
	return lines
}

// mountIsDockerSocket reports whether a "mounts" array entry (either the
// short-form "source=...,target=...,type=bind" string, or the long-form
// object) targets /var/run/docker.sock.
func mountIsDockerSocket(entry []byte) bool {
	var short string
	if err := json.Unmarshal(entry, &short); err == nil {
		return strings.Contains(short, "/var/run/docker.sock")
	}
	var obj mountObj
	if err := json.Unmarshal(entry, &obj); err == nil {
		return strings.Contains(obj.Source, "/var/run/docker.sock") ||
			strings.Contains(obj.Target, "/var/run/docker.sock")
	}
	return false
}

// runArgsDockerSocket reports whether runArgs contains a -v/--mount flag
// (and its following value, or combined via "=") that bind-mounts
// /var/run/docker.sock.
func runArgsDockerSocket(runArgs []string) bool {
	for i, a := range runArgs {
		if a == "-v" || a == "--volume" || a == "--mount" {
			if i+1 < len(runArgs) && strings.Contains(runArgs[i+1], "/var/run/docker.sock") {
				return true
			}
			continue
		}
		if strings.HasPrefix(a, "-v=") || strings.HasPrefix(a, "--volume=") || strings.HasPrefix(a, "--mount=") {
			if strings.Contains(a, "/var/run/docker.sock") {
				return true
			}
		}
	}
	return false
}

// runArgsDangerousCaps returns the dangerous flags found in runArgs:
// "--cap-add=ALL" (or "--cap-add ALL") or any of dangerousCaps.
func runArgsDangerousCaps(runArgs []string) []string {
	var found []string
	for i, a := range runArgs {
		var val string
		switch {
		case a == "--cap-add":
			if i+1 < len(runArgs) {
				val = runArgs[i+1]
			}
		case strings.HasPrefix(a, "--cap-add="):
			val = strings.TrimPrefix(a, "--cap-add=")
		default:
			continue
		}
		val = strings.ToUpper(strings.TrimSpace(val))
		if val == "ALL" {
			found = append(found, "--cap-add=ALL")
			continue
		}
		for _, cap := range dangerousCaps {
			if val == cap {
				found = append(found, "--cap-add="+cap)
			}
		}
	}
	return found
}

// CheckOptions bundles the resolved auxiliary files CheckDevContainer may
// need in addition to the parsed devcontainer.json itself.
type CheckOptions struct {
	// DevContainerPath is the devcontainer.json path, used for reporting and
	// for resolving relative build.dockerfile / dockerComposeFile paths.
	DevContainerPath string
	// RawJSON is the original (pre-JSONC-strip) file content, used to locate
	// line numbers and inline ignore comments.
	RawJSON []byte
	// DockerfileData is the resolved Dockerfile content, if build.dockerfile
	// (or legacy dockerFile) was set and the file was found; nil otherwise.
	DockerfileData []byte
	// ComposeFiles maps each resolved dockerComposeFile path to its content,
	// for files that were found and readable.
	ComposeFiles map[string][]byte
}

// CheckDevContainer runs devcontainergap's v0.1 checks and returns every
// non-ignored Finding, sorted for deterministic output.
func CheckDevContainer(dc *DevContainer, opts CheckOptions) []Finding {
	inline := inlineIgnores(opts.RawJSON)
	base := filepath.Base(opts.DevContainerPath)

	var findings []Finding
	add := func(code string, sev Severity, line int, msg string) {
		if isInlineIgnored(inline, line, code) {
			return
		}
		findings = append(findings, Finding{
			Code: code, Severity: sev, Message: msg, File: base, Line: line,
		})
	}

	// DC001: privileged: true
	if dc.Privileged != nil && *dc.Privileged {
		line := findFirstLine(opts.RawJSON, privilegedLinePattern)
		add("DC001", Blocker, line,
			`"privileged": true grants the dev container full host device and kernel access, effectively removing container isolation`)
	}

	// DC002: docker.sock mounted, via mounts[] or legacy runArgs -v/--mount.
	dockSockLine := 0
	dockSockFound := false
	for _, m := range dc.Mounts {
		if mountIsDockerSocket(m) {
			dockSockFound = true
			break
		}
	}
	if !dockSockFound && runArgsDockerSocket(dc.RunArgs) {
		dockSockFound = true
	}
	if dockSockFound {
		if lines := findLinesContaining(opts.RawJSON, "docker.sock"); len(lines) > 0 {
			dockSockLine = lines[0]
		}
		add("DC002", Blocker, dockSockLine,
			`/var/run/docker.sock is bind-mounted into the container, granting root-equivalent control of the host's Docker daemon`)
	}

	// DC003: --cap-add=ALL or a dangerous specific capability in runArgs.
	if caps := runArgsDangerousCaps(dc.RunArgs); len(caps) > 0 {
		line := findFirstLine(opts.RawJSON, regexp.MustCompile(`(?i)cap-add`))
		add("DC003", Warning, line,
			fmt.Sprintf("runArgs grants a broad/dangerous capability without documented justification: %s", strings.Join(caps, ", ")))
	}

	// DC004: no remoteUser, and the referenced Dockerfile (if resolvable)
	// has no USER instruction.
	if dc.RemoteUser == "" {
		if opts.DockerfileData != nil {
			if !dockerfileHasUserInstruction(opts.DockerfileData) {
				add("DC004", Warning, 0,
					`no "remoteUser" set in devcontainer.json and the referenced Dockerfile has no USER instruction — the container defaults to running as root`)
			}
		}
		// If the Dockerfile isn't resolvable, devcontainergap can't tell
		// whether a base image's own default user is non-root, so DC004 is
		// deliberately skipped rather than guessed at (see DETAILS.md).
	}

	// Best-effort docker-compose.yml scan (out-of-scope beyond this single
	// check — see DETAILS.md).
	for path, data := range opts.ComposeFiles {
		if lineNum := composeHasPrivileged(data); lineNum > 0 {
			findings = append(findings, Finding{
				Code:     "DC001",
				Severity: Blocker,
				File:     filepath.Base(path),
				Line:     lineNum,
				Message:  `"privileged: true" found in the referenced docker-compose file`,
			})
		}
	}

	return findings
}
