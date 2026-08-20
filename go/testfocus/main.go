package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 || args[0] != "rank" {
		fmt.Fprintln(stderr, "usage: testfocus rank --coverage=<coverage.out> [--repo=.] [--top=10] [--json]")
		return 2
	}

	coveragePath := ""
	repoPath := "."
	top := 0
	jsonOut := false

	for _, a := range args[1:] {
		switch {
		case strings.HasPrefix(a, "--coverage="):
			coveragePath = strings.TrimPrefix(a, "--coverage=")
		case strings.HasPrefix(a, "--repo="):
			repoPath = strings.TrimPrefix(a, "--repo=")
		case strings.HasPrefix(a, "--top="):
			n, err := strconv.Atoi(strings.TrimPrefix(a, "--top="))
			if err != nil {
				fmt.Fprintf(stderr, "invalid --top value: %v\n", err)
				return 2
			}
			top = n
		case a == "--json":
			jsonOut = true
		default:
			fmt.Fprintf(stderr, "unknown argument: %s\n", a)
			return 2
		}
	}

	if coveragePath == "" {
		fmt.Fprintln(stderr, "missing required --coverage=<coverage.out>")
		return 2
	}

	f, err := os.Open(coveragePath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	defer f.Close()

	coverage, err := ParseProfile(f)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	files := make([]string, 0, len(coverage))
	for file := range coverage {
		files = append(files, file)
	}
	sort.Strings(files)

	churn, err := LoadChurnFromGit(repoPath, files)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	ranked := RankFiles(coverage, churn)

	if jsonOut {
		out, err := RenderJSON(ranked, top)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, out)
	} else {
		fmt.Fprintln(stdout, RenderText(ranked, top))
	}

	// testfocus is an informational ranking tool, not a pass/fail gate:
	// exit 0 whenever it ran successfully, regardless of findings.
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
