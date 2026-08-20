// Command gitopsdrift detects resource-level drift between a GitOps-declared
// desired state (rendered manifests, e.g. from `kustomize build` or
// `argocd app manifests`) and the actual live state of a cluster (e.g. a
// directory of `kubectl get -o yaml` dumps).
//
// Exit codes:
//
//	0  no actionable drift found
//	1  drift found (DRIFT001/DRIFT002, or DRIFT003 with --strict)
//	2  usage error
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gitopsdrift", flag.ContinueOnError)
	fs.SetOutput(stderr)
	desiredDir := fs.String("desired", "", "directory of desired-state manifests (required)")
	liveDir := fs.String("live", "", "directory of live-cluster manifests (required)")
	strict := fs.Bool("strict", false, "also report live resources not declared in desired state (DRIFT003)")
	jsonOut := fs.Bool("json", false, "emit findings as JSON")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *desiredDir == "" || *liveDir == "" {
		fmt.Fprintln(stderr, "gitopsdrift: --desired and --live are required")
		fs.Usage()
		return 2
	}

	desired, err := LoadDir(*desiredDir)
	if err != nil {
		fmt.Fprintf(stderr, "gitopsdrift: reading --desired: %v\n", err)
		return 2
	}
	live, err := LoadDir(*liveDir)
	if err != nil {
		fmt.Fprintf(stderr, "gitopsdrift: reading --live: %v\n", err)
		return 2
	}

	findings := Compare(desired, live, Options{Strict: *strict})

	if *jsonOut {
		if err := WriteJSON(stdout, findings); err != nil {
			fmt.Fprintf(stderr, "gitopsdrift: %v\n", err)
			return 2
		}
	} else {
		WriteText(stdout, findings)
	}

	if HasBlocking(findings, *strict) {
		return 1
	}
	return 0
}
