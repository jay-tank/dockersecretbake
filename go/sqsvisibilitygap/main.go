package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const usage = `usage: sqsvisibilitygap --iac <path> --go <path> [--json] [--strict]

  --iac <path>   Terraform (.tf) or CloudFormation/SAM (.json/.yaml/.yml)
                 file or directory declaring aws_sqs_queue / AWS::SQS::Queue
                 resources. Required.
  --go <path>    Go source file or directory containing SQS consumer code
                 (ReceiveMessage/ReceiveMessageWithContext call sites).
                 Required.
  --json         Emit machine-readable JSON instead of human-readable text.
  --strict       Treat SV002 (warning) findings as build-failing, like SV001.
`

func run(args []string, stdout, stderr io.Writer) int {
	var iacPath, goPath string
	jsonOut := false
	strict := false

	i := 0
	for i < len(args) {
		switch args[i] {
		case "--iac":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "--iac requires a path argument")
				fmt.Fprint(stderr, usage)
				return 2
			}
			iacPath = args[i+1]
			i += 2
		case "--go":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "--go requires a path argument")
				fmt.Fprint(stderr, usage)
				return 2
			}
			goPath = args[i+1]
			i += 2
		case "--json":
			jsonOut = true
			i++
		case "--strict":
			strict = true
			i++
		case "-h", "--help":
			fmt.Fprint(stdout, usage)
			return 0
		default:
			fmt.Fprintf(stderr, "unrecognized argument: %s\n", args[i])
			fmt.Fprint(stderr, usage)
			return 2
		}
	}

	if iacPath == "" || goPath == "" {
		fmt.Fprintln(stderr, "both --iac and --go are required")
		fmt.Fprint(stderr, usage)
		return 2
	}

	queues, err := loadQueues(iacPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	consumers, err := ParseGoConsumersPath(goPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	report := CrossReference(queues, consumers)

	if jsonOut {
		out, err := RenderJSON(report)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, out)
	} else {
		fmt.Fprint(stdout, RenderText(report))
	}

	if report.HasBlockers() {
		return 1
	}
	if strict && report.HasWarnings() {
		return 1
	}
	return 0
}

// loadQueues dispatches to the Terraform or CloudFormation parser based on
// file extension. For a directory, both parsers run and their results are
// combined, since a real infra repo may mix .tf and CFN/SAM files.
func loadQueues(path string) ([]Queue, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() {
		ext := strings.ToLower(filepath.Ext(path))
		switch ext {
		case ".tf":
			return ParseTerraformPath(path)
		case ".json", ".yaml", ".yml":
			return ParseCloudFormationPath(path)
		default:
			return nil, fmt.Errorf("%s: unrecognized IaC file extension (expected .tf, .json, .yaml, or .yml)", path)
		}
	}

	var all []Queue
	tfQueues, err := ParseTerraformPath(path)
	if err != nil {
		return nil, err
	}
	all = append(all, tfQueues...)

	cfnQueues, err := ParseCloudFormationPath(path)
	if err != nil {
		return nil, err
	}
	all = append(all, cfnQueues...)

	return all, nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
