package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprintln(stderr, "usage: ridrift check <commitments.csv> [--json] [--min-utilization N] [--min-coverage N]")
		return 2
	}

	path := args[1]
	jsonOut := false
	th := DefaultThresholds()

	rest := args[2:]
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case "--json":
			jsonOut = true
		case "--min-utilization":
			if i+1 >= len(rest) {
				fmt.Fprintln(stderr, "--min-utilization requires a value")
				return 2
			}
			i++
			v, err := strconv.ParseFloat(rest[i], 64)
			if err != nil {
				fmt.Fprintf(stderr, "invalid --min-utilization value %q: %v\n", rest[i], err)
				return 2
			}
			th.MinUtilizationPct = v
		case "--min-coverage":
			if i+1 >= len(rest) {
				fmt.Fprintln(stderr, "--min-coverage requires a value")
				return 2
			}
			i++
			v, err := strconv.ParseFloat(rest[i], 64)
			if err != nil {
				fmt.Fprintf(stderr, "invalid --min-coverage value %q: %v\n", rest[i], err)
				return 2
			}
			th.MinCoveragePct = v
		default:
			fmt.Fprintf(stderr, "unknown flag %q\n", rest[i])
			return 2
		}
	}

	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	defer f.Close()

	commitments, err := ParseCommitments(f)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	findings := ApplyRules(commitments, th)

	if jsonOut {
		out, err := RenderJSON(findings)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, out)
	} else {
		fmt.Fprintln(stdout, RenderText(findings))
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
