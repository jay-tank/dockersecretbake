package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Backend is one `terraform { backend "<type>" { ... } }` block found while
// scanning a directory of .tf files.
type Backend struct {
	Type string // e.g. "s3", "gcs", "azurerm", "consul", "local"
	File string // relative file path
	Line int    // 1-based line number of the "backend" keyword

	// Raw attributes relevant to the locking checks, extracted verbatim
	// (as their raw HCL attribute text, not HCL-evaluated) from the
	// backend block body. Empty string means the attribute was not
	// present at all.
	DynamoDBTable string // s3: dynamodb_table = "..."
	UseLockfile   string // s3: use_lockfile = true/false (raw text, e.g. "true")
	LockAttr      string // consul: lock = true/false (raw text)
}

var (
	terraformBlockStartRe = regexp.MustCompile(`terraform\s*\{`)
	backendStartRe        = regexp.MustCompile(`backend\s*"([a-zA-Z0-9_-]+)"\s*\{`)

	dynamoDBTableRe = regexp.MustCompile(`dynamodb_table\s*=\s*"([^"]*)"`)
	useLockfileRe   = regexp.MustCompile(`use_lockfile\s*=\s*(true|false)`)
	lockAttrRe      = regexp.MustCompile(`(?:^|\n)\s*lock\s*=\s*(true|false)`)
)

// extractBlock returns the content between the matching braces that start
// right after openIdx (the index of the character immediately following
// the opening '{'), handling nested braces. openIdx must point at the
// index right after the '{'.
func extractBlock(s string, openIdx int) (string, bool) {
	depth := 1
	for i := openIdx; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[openIdx:i], true
			}
		}
	}
	return "", false
}

// lineOf returns the 1-based line number of byte offset idx in s.
func lineOf(s string, idx int) int {
	if idx < 0 {
		return 0
	}
	if idx > len(s) {
		idx = len(s)
	}
	return strings.Count(s[:idx], "\n") + 1
}

// findTFFiles returns every *.tf file directly inside dir (not recursive --
// a single Terraform root module's backend configuration lives in one
// directory), sorted by filename for deterministic output.
func findTFFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(e.Name(), ".tf") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	return files, nil
}

// ScanDir parses every .tf file directly inside dir and returns every
// `terraform { backend "<type>" { ... } }` block found, in file-then-line
// order.
func ScanDir(dir string) ([]Backend, error) {
	names, err := findTFFiles(dir)
	if err != nil {
		return nil, err
	}

	var backends []Backend
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		backends = append(backends, parseFile(string(data), name)...)
	}
	return backends, nil
}

// parseFile extracts every backend block from one .tf file's content.
func parseFile(content, relPath string) []Backend {
	var backends []Backend

	search := content
	offset := 0
	for {
		tfLoc := terraformBlockStartRe.FindStringIndex(search)
		if tfLoc == nil {
			break
		}
		tfBlock, ok := extractBlock(search, tfLoc[1])
		if !ok {
			break
		}

		if bLoc := backendStartRe.FindStringSubmatchIndex(tfBlock); bLoc != nil {
			backendType := tfBlock[bLoc[2]:bLoc[3]]
			body, ok := extractBlock(tfBlock, bLoc[1])
			if !ok {
				body = ""
			}

			b := Backend{
				Type: backendType,
				File: relPath,
				Line: lineOf(content, offset+tfLoc[0]),
			}
			if m := dynamoDBTableRe.FindStringSubmatch(body); m != nil {
				b.DynamoDBTable = m[1]
			}
			if m := useLockfileRe.FindStringSubmatch(body); m != nil {
				b.UseLockfile = m[1]
			}
			if m := lockAttrRe.FindStringSubmatch(body); m != nil {
				b.LockAttr = m[1]
			}
			backends = append(backends, b)
		}

		// Advance past this terraform{} block (the whole block, not just
		// its opening) so a later terraform{} block in the same file is
		// also found.
		consumed := tfLoc[1] + len(tfBlock) + 1 // +1 for the closing '}'
		if consumed <= 0 || consumed > len(search) {
			break
		}
		offset += consumed
		search = search[consumed:]
	}

	return backends
}
