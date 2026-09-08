package main

import (
	"fmt"
	"sort"
)

// Severity of a finding.
type Severity string

const (
	Blocker Severity = "blocker"
	Warn    Severity = "warn"
)

// Finding is one reported issue.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Backend  string   `json:"backend"`
	Message  string   `json:"message"`
}

// Check runs the v0.1 rules against every backend block found:
//
//	TL001 (blocker) - the backend type has no locking mechanism at all in
//	                    effect: either a backend type with no built-in
//	                    locking and no locking explicitly configured (s3
//	                    without dynamodb_table and without use_lockfile),
//	                    or a backend type whose locking has been explicitly
//	                    disabled (consul with lock = false).
//	TL002 (warn)     - local backend: locking works (OS filesystem locks)
//	                    but is inherently single-machine, so it cannot
//	                    coordinate concurrent runs across a team -- a
//	                    softer, different-shaped finding than TL001.
//
// gcs and azurerm are never flagged: both provide locking automatically,
// with no separate configuration possible or required. See DETAILS.md for
// the full, sourced, per-backend-type rationale.
func Check(backends []Backend) []Finding {
	var findings []Finding
	for _, b := range backends {
		findings = append(findings, checkBackend(b)...)
	}
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		return findings[i].Code < findings[j].Code
	})
	return findings
}

func checkBackend(b Backend) []Finding {
	switch b.Type {
	case "s3":
		return checkS3(b)
	case "consul":
		return checkConsul(b)
	case "local":
		return []Finding{{
			Code:     "TL002",
			Severity: Warn,
			File:     b.File,
			Line:     b.Line,
			Backend:  b.Type,
			Message: "backend \"local\" locks its state file with OS-level filesystem locks, which only work on a " +
				"single machine -- two engineers (or two CI runners) each with their own copy of the state file " +
				"can still run \"terraform apply\" concurrently and corrupt/diverge state, since there is no shared " +
				"lock. Use a remote backend (s3 with locking enabled, gcs, azurerm, or consul) for any team/CI setup.",
		}}
	case "gcs":
		// GCS backend uses Cloud Storage object locking (a <prefix>/<workspace>.tflock
		// object created via conditional writes) automatically, for every GCS backend
		// configuration -- there is no separate attribute to enable or disable it, so
		// it can never be misconfigured. Never flagged. See DETAILS.md.
		return nil
	case "azurerm":
		// azurerm backend takes a lease on the state blob automatically on every
		// write operation (Azure Blob Storage native leasing) -- again, no separate
		// configuration exists. Never flagged. See DETAILS.md.
		return nil
	default:
		// Unrecognized/other backend type (e.g. "remote", "http", "kubernetes",
		// "cos", "pg", etc.) -- out of scope for v0.1's verified, backend-specific
		// rules. Not flagged, to avoid false positives from a locking model we
		// have not verified.
		return nil
	}
}

func checkS3(b Backend) []Finding {
	hasDynamoDB := b.DynamoDBTable != ""
	hasNativeLock := b.UseLockfile == "true"

	if hasDynamoDB || hasNativeLock {
		return nil
	}

	return []Finding{{
		Code:     "TL001",
		Severity: Blocker,
		File:     b.File,
		Line:     b.Line,
		Backend:  b.Type,
		Message: fmt.Sprintf(
			"backend \"s3\" has no state locking configured: no \"dynamodb_table\" attribute (the classic "+
				"DynamoDB-based locking mechanism) and no \"use_lockfile = true\" (S3 native locking via "+
				"conditional writes, available since Terraform 1.9/GA in 1.10+, with dynamodb_table now "+
				"deprecated as of Terraform 1.11+). Without one of these, two concurrent \"terraform apply\"/"+
				"\"plan\" runs against this backend can write the state file simultaneously and corrupt or "+
				"silently lose state. Add \"use_lockfile = true\" (preferred on Terraform >= 1.9) or a "+
				"\"dynamodb_table\" pointing at a DynamoDB table dedicated to state locking."),
	}}
}

func checkConsul(b Backend) []Finding {
	if b.LockAttr == "false" {
		return []Finding{{
			Code:     "TL001",
			Severity: Blocker,
			File:     b.File,
			Line:     b.Line,
			Backend:  b.Type,
			Message: "backend \"consul\" has locking explicitly disabled (\"lock = false\"). Consul's backend " +
				"locks by default via its session mechanism, but this configuration turns that off -- two " +
				"concurrent \"terraform apply\"/\"plan\" runs against this backend can now write state " +
				"simultaneously and corrupt or silently lose state. Remove the \"lock = false\" attribute " +
				"(or set it to \"true\") unless you have a specific, understood reason to run without locking.",
		}}
	}
	// consul locks via a session-based mechanism by default with no
	// attribute present at all, and equally when lock = true is explicit.
	// Never flagged in either case.
	return nil
}
