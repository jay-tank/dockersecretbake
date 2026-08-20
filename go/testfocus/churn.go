package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// LoadChurnFromGit computes a commit-churn count per file tracked in the
// coverage profile, by shelling out to `git log --follow --format=%H --
// <file>` for each file and counting the lines returned. repoPath is the
// working directory git commands are run from.
//
// This is a thin wrapper around the real git binary and is intentionally
// not covered by unit tests with a live repository — see rank_test.go /
// churn_test.go for the pure, injectable scoring logic this feeds into.
func LoadChurnFromGit(repoPath string, files []string) (map[string]int, error) {
	churn := make(map[string]int, len(files))
	for _, file := range files {
		count, err := commitCount(repoPath, file)
		if err != nil {
			return nil, fmt.Errorf("churn for %s: %w", file, err)
		}
		churn[file] = count
	}
	return churn, nil
}

func commitCount(repoPath, file string) (int, error) {
	cmd := exec.Command("git", "log", "--follow", "--format=%H", "--", file)
	cmd.Dir = repoPath
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		// A repo with no commits yet (or a file git has never tracked)
		// makes `git log` exit non-zero; treat that as zero churn rather
		// than a hard failure, since it's a common, benign case.
		return 0, nil
	}
	trimmed := strings.TrimSpace(out.String())
	if trimmed == "" {
		return 0, nil
	}
	return len(strings.Split(trimmed, "\n")), nil
}
