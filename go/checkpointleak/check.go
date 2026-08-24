package main

// Options controls a Check run.
type Options struct {
	ExcludeDirs []string
	Strict      bool // also fail the exit code on CL002 (warning) findings
}

// DefaultOptions returns the built-in default configuration.
func DefaultOptions() Options {
	return Options{
		ExcludeDirs: append([]string(nil), defaultExcludeDirs...),
		Strict:      false,
	}
}

// Check scans repoRoot (which must be a git repository) for git-tracked,
// LFS-uncovered ML checkpoint/weight files and returns the findings.
func Check(repoRoot string, opts Options) ([]Finding, error) {
	candidates, err := FindCheckpointFiles(repoRoot, opts.ExcludeDirs)
	if err != nil {
		return nil, err
	}

	git := newGitRunner(repoRoot)
	var findings []Finding

	for _, c := range candidates {
		tracked, err := git.isTracked(c.RelPath)
		if err != nil {
			return nil, err
		}

		lfsCovered := isLFSCovered(repoRoot, c.AbsPath)
		if lfsCovered {
			// Covered by Git LFS, whether tracked or not: this is the
			// correct, intended state for a checkpoint file, nothing to
			// report.
			continue
		}

		switch {
		case tracked:
			findings = append(findings, newCL001(c.RelPath, c.Size))
		case !isEffectivelyGitignored(repoRoot, c.AbsPath):
			findings = append(findings, newCL002(c.RelPath, c.Size))
		}
		// Untracked AND gitignored AND not LFS-covered: nothing to report,
		// the file cannot be accidentally committed as-is.
	}

	return findings, nil
}
