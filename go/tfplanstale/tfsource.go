package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// HashTFSource computes a deterministic sha256 hash of the whitespace-
// normalized, concatenated content of every *.tf file directly inside dir
// (not recursive -- matching how a single Terraform root module's source
// files are laid out in one directory).
//
// Design trade-off (documented in DETAILS.md): this is a full-file-content
// hash, not a semantic HCL diff. ANY change to any .tf file in the
// directory -- including a comment-only edit or reordering of blocks --
// will change the hash and therefore be flagged as stale. This is a
// deliberate, conservative choice: a false positive costs a team an
// unnecessary re-plan, while a false negative (a genuinely stale plan
// silently treated as fresh) can apply infrastructure changes that no
// longer match the reviewed source. tfplanstale always errs toward the
// former.
func HashTFSource(dir string) (string, []string, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return "", nil, fmt.Errorf("tf source directory: %w", err)
	}
	if !info.IsDir() {
		return "", nil, fmt.Errorf("tf source path %q is not a directory", dir)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, fmt.Errorf("read tf source directory: %w", err)
	}

	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(e.Name(), ".tf") {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return "", nil, fmt.Errorf("no .tf files found in %q", dir)
	}
	sort.Strings(names)

	h := sha256.New()
	for _, name := range names {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return "", nil, fmt.Errorf("read %s: %w", name, err)
		}
		normalized := normalizeWhitespace(content)
		// Include the filename in the hash input so that renaming a file
		// (even with identical content) is also treated as a change.
		fmt.Fprintf(h, "---FILE:%s---\n", name)
		h.Write(normalized)
		h.Write([]byte("\n"))
	}

	return "sha256:" + hex.EncodeToString(h.Sum(nil)), names, nil
}

// normalizeWhitespace applies minimal, deterministic whitespace
// normalization: CRLF/CR line endings are converted to LF, and trailing
// whitespace on each line is trimmed. No other normalization (comment
// stripping, HCL parsing, block reordering, etc.) is performed -- see the
// trade-off note on HashTFSource and DETAILS.md.
func normalizeWhitespace(content []byte) []byte {
	s := strings.ReplaceAll(string(content), "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	return []byte(strings.Join(lines, "\n"))
}
