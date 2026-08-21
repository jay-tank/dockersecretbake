package main

import (
	"fmt"
	"io"
	"os"
)

const usage = `usage:
  tfplanstale record <planfile.json> <tf-dir> --out <manifest.json>
  tfplanstale check <manifest.json> <tf-dir> [--json]

record: parse the output of "terraform show -json <planfile>" (as
  <planfile.json>) together with the current .tf source in <tf-dir>, and
  write a manifest file capturing both hashes. Run this at plan-generation
  time, in the same pipeline stage that produces the plan.

check: recompute the current .tf source hash in <tf-dir> and compare it
  against the hash recorded in <manifest.json>. Run this at apply-time,
  immediately before "terraform apply <planfile>".

exit codes:
  0  fresh (source hash matches the recorded hash)
  1  TP001: stale (source hash does not match -- do not apply, re-plan)
  2  usage error (bad arguments, missing/unparseable files, no .tf files)
`

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		fmt.Fprint(stderr, usage)
		return 2
	}

	switch args[0] {
	case "record":
		return runRecord(args[1:], stdout, stderr)
	case "check":
		return runCheck(args[1:], stdout, stderr)
	default:
		fmt.Fprint(stderr, usage)
		return 2
	}
}

func runRecord(args []string, stdout, stderr io.Writer) int {
	var planPath, tfDir, outPath string
	var positional []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--out" {
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "--out requires a path argument")
				return 2
			}
			outPath = args[i+1]
			i++
			continue
		}
		positional = append(positional, args[i])
	}
	if len(positional) != 2 || outPath == "" {
		fmt.Fprint(stderr, usage)
		return 2
	}
	planPath, tfDir = positional[0], positional[1]

	planData, err := os.ReadFile(planPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	planConfigHash, err := ExtractPlanConfigHash(planData)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	tfHash, _, err := HashTFSource(tfDir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	m := Manifest{
		Version:              ManifestVersion,
		PlanFile:             planPath,
		TFDir:                tfDir,
		PlanConfigHash:       planConfigHash,
		TFSourceHashAtRecord: tfHash,
		RecordedAt:           nowRFC3339(),
	}

	if err := WriteManifest(outPath, m); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	fmt.Fprintf(stdout, "recorded manifest %s (tf source hash %s)\n", outPath, tfHash)
	return 0
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	jsonOut := false
	var positional []string
	for _, a := range args {
		if a == "--json" {
			jsonOut = true
			continue
		}
		positional = append(positional, a)
	}
	if len(positional) != 2 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	manifestPath, tfDir := positional[0], positional[1]

	m, err := ReadManifest(manifestPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	currentHash, _, err := HashTFSource(tfDir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	var findings []Finding
	if currentHash != m.TFSourceHashAtRecord {
		findings = append(findings, Finding{
			Rule:     RuleTFSourceMismatch,
			Severity: SeverityBlocker,
			Message:  "current .tf source does not match the source recorded at plan-generation time -- the saved plan is stale, do not apply it, regenerate the plan",
		})
	}

	if jsonOut {
		out, err := RenderJSON(findings, m.TFSourceHashAtRecord, currentHash, m.PlanConfigHash)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, out)
	} else {
		fmt.Fprintln(stdout, RenderText(findings, m.TFSourceHashAtRecord, currentHash))
	}

	if len(findings) > 0 {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
