package main

import (
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

const usage = `usage: shellhistleak scan [file...] [--json] [--strict] [--format=bash|zsh|fish]

  scan [file...]        scan the given shell history file(s) for secret-shaped
                         command-line arguments. With no files given, scans
                         the current user's default history files that exist:
                         ~/.bash_history, ~/.zsh_history, ~/.local/share/fish/fish_history
  --json                 emit machine-readable JSON instead of text
  --strict               also fail (exit 1) on SH002 (lower-confidence) findings
  --format=bash|zsh|fish force the parser format for ALL given files, instead
                         of auto-detecting per file from filename/content

Exit codes:
  0  no blocker findings (SH001), and no SH002 findings if --strict
  1  at least one blocker finding, or an SH002 finding under --strict
  2  usage error (no history file found / unreadable / bad flags)
`

// defaultHistoryPaths returns the conventional default shell history file
// locations for the current user, in the order they're checked.
func defaultHistoryPaths() []string {
	// $HOME is checked first (and takes precedence) since it's the
	// standard shell convention these history files themselves follow,
	// and it lets tests/users override the lookup without touching the
	// system user database.
	home := os.Getenv("HOME")
	if home == "" {
		if u, err := user.Current(); err == nil {
			home = u.HomeDir
		}
	}
	if home == "" {
		return nil
	}
	return []string{
		filepath.Join(home, ".bash_history"),
		filepath.Join(home, ".zsh_history"),
		filepath.Join(home, ".local", "share", "fish", "fish_history"),
	}
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 || args[0] != "scan" {
		fmt.Fprint(stderr, usage)
		return 2
	}

	jsonOut := false
	strict := false
	var forceFormat HistoryFormat
	var files []string

	for _, a := range args[1:] {
		switch {
		case a == "--json":
			jsonOut = true
		case a == "--strict":
			strict = true
		case strings.HasPrefix(a, "--format="):
			v := strings.TrimPrefix(a, "--format=")
			switch v {
			case "bash":
				forceFormat = FormatBash
			case "zsh":
				forceFormat = FormatZsh
			case "fish":
				forceFormat = FormatFish
			default:
				fmt.Fprintf(stderr, "unknown --format value: %s (expected bash, zsh, or fish)\n\n%s", v, usage)
				return 2
			}
		case strings.HasPrefix(a, "--"):
			fmt.Fprintf(stderr, "unknown flag: %s\n\n%s", a, usage)
			return 2
		default:
			files = append(files, a)
		}
	}

	if len(files) == 0 {
		candidates := defaultHistoryPaths()
		for _, c := range candidates {
			if info, err := os.Stat(c); err == nil && !info.IsDir() {
				files = append(files, c)
			}
		}
		if len(files) == 0 {
			fmt.Fprintln(stderr, "no history file given and no default shell history file was found (looked for ~/.bash_history, ~/.zsh_history, ~/.local/share/fish/fish_history)")
			return 2
		}
	} else {
		for _, f := range files {
			info, err := os.Stat(f)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 2
			}
			if info.IsDir() {
				fmt.Fprintf(stderr, "%s is a directory, not a history file\n", f)
				return 2
			}
		}
	}

	findings, err := ScanFiles(files, forceFormat)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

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

	fail := false
	for _, f := range findings {
		if f.Severity == Blocker {
			fail = true
		}
		if strict && f.Rule == SH002 {
			fail = true
		}
	}
	if fail {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
