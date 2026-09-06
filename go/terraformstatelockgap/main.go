package main

import (
	"fmt"
	"io"
	"os"
)

const usage = `usage: terraformstatelockgap check <tf-dir> [--json]

check: scan every *.tf file directly inside <tf-dir> for
  "terraform { backend "<type>" { ... } }" blocks, and flag any backend
  configuration that is missing state locking (risking two concurrent
  "terraform apply"/"plan" runs corrupting the state file simultaneously).

exit codes:
  0  clean (no backend block found, or every backend found has locking)
  1  TL001: a backend is missing locking entirely (blocker)
  2  usage error (directory not found, bad arguments)
`

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprint(stderr, usage)
		return 2
	}

	dir := args[1]
	jsonOut := false
	for _, a := range args[2:] {
		if a == "--json" {
			jsonOut = true
			continue
		}
		fmt.Fprint(stderr, usage)
		return 2
	}

	info, err := os.Stat(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if !info.IsDir() {
		fmt.Fprintf(stderr, "terraformstatelockgap: %q is not a directory\n", dir)
		return 2
	}

	backends, err := ScanDir(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	// No backend block found in any .tf file is informational/clean, not
	// an error: not every Terraform config declares a remote backend
	// explicitly.
	findings := Check(backends)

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
