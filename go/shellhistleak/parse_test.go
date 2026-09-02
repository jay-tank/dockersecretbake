package main

import "testing"

func TestDetectFormatByFilename(t *testing.T) {
	cases := map[string]HistoryFormat{
		"/home/user/.bash_history":                  FormatBash,
		"/home/user/.zsh_history":                   FormatZsh,
		"/home/user/.local/share/fish/fish_history": FormatFish,
	}
	for path, want := range cases {
		got := DetectFormat(path, "")
		if got != want {
			t.Errorf("DetectFormat(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestDetectFormatBySniffing(t *testing.T) {
	if got := DetectFormat("myhistory.txt", "- cmd: echo hi\n  when: 1\n"); got != FormatFish {
		t.Errorf("expected fish sniff, got %q", got)
	}
	if got := DetectFormat("myhistory.txt", ": 1700000000:0;echo hi\n"); got != FormatZsh {
		t.Errorf("expected zsh sniff, got %q", got)
	}
	if got := DetectFormat("myhistory.txt", "echo hi\nls\n"); got != FormatBash {
		t.Errorf("expected bash fallback, got %q", got)
	}
}

func TestParseBashOrZsh_PlainBash(t *testing.T) {
	content := "cd /tmp\n\nls -la\n"
	lines := ParseBashOrZsh(content)
	if len(lines) != 2 {
		t.Fatalf("expected 2 non-blank lines, got %d: %+v", len(lines), lines)
	}
	if lines[0].Command != "cd /tmp" || lines[0].Line != 1 {
		t.Errorf("unexpected first line: %+v", lines[0])
	}
	if lines[1].Command != "ls -la" || lines[1].Line != 3 {
		t.Errorf("expected line 3 (blank line 2 preserved in numbering), got %+v", lines[1])
	}
}

func TestParseBashOrZsh_ExtendedZshStripsMetadata(t *testing.T) {
	content := ": 1700000000:0;curl -H \"Authorization: Bearer xyz\" https://example.com\n"
	lines := ParseBashOrZsh(content)
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}
	want := `curl -H "Authorization: Bearer xyz" https://example.com`
	if lines[0].Command != want {
		t.Errorf("expected metadata stripped, got %q", lines[0].Command)
	}
}

func TestParseFish(t *testing.T) {
	content := "- cmd: echo hello\n  when: 1700000000\n- cmd: ls -la\n  when: 1700000001\n"
	lines := ParseFish(content)
	if len(lines) != 2 {
		t.Fatalf("expected 2 commands, got %d: %+v", len(lines), lines)
	}
	if lines[0].Command != "echo hello" || lines[0].Line != 1 {
		t.Errorf("unexpected first entry: %+v", lines[0])
	}
	if lines[1].Command != "ls -la" || lines[1].Line != 3 {
		t.Errorf("unexpected second entry: %+v", lines[1])
	}
}

func TestParseFish_IgnoresNonCmdLines(t *testing.T) {
	content := "- cmd: echo hi\n  when: 123\n  paths:\n    - /tmp/foo\n"
	lines := ParseFish(content)
	if len(lines) != 1 {
		t.Fatalf("expected 1 command, got %d: %+v", len(lines), lines)
	}
}
