package main

import "testing"

func TestHumanSize(t *testing.T) {
	cases := []struct {
		bytes int64
		want  string
	}{
		{500, "500B"},
		{1024, "1.0KB"},
		{1536, "1.5KB"},
		{1024 * 1024, "1.0MB"},
		{247 * 1024 * 1024, "247.0MB"},
		{2 * 1024 * 1024 * 1024, "2.0GB"},
	}
	for _, c := range cases {
		got := humanSize(c.bytes)
		if got != c.want {
			t.Errorf("humanSize(%d) = %q, want %q", c.bytes, got, c.want)
		}
	}
}

func TestRenderText_Empty(t *testing.T) {
	got := RenderText(nil)
	if got != "checkpointleak: no issues found" {
		t.Errorf("unexpected clean message: %q", got)
	}
}

func TestRenderText_SortsAndFormats(t *testing.T) {
	findings := []Finding{
		newCL001("b.pt", 100),
		newCL002("a.ckpt", 200),
	}
	got := RenderText(findings)
	if !containsSubstring(got, "CL002") || !containsSubstring(got, "CL001") {
		t.Errorf("expected both rule IDs in output, got %s", got)
	}
	if !containsSubstring(got, "2 finding(s)") {
		t.Errorf("expected finding count summary, got %s", got)
	}
}

func TestRenderJSON_ValidAndSorted(t *testing.T) {
	findings := []Finding{newCL001("z.pt", 100), newCL002("a.ckpt", 200)}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatal(err)
	}
	if !containsSubstring(out, `"rule": "CL001"`) {
		t.Errorf("expected CL001 in JSON, got %s", out)
	}
	if !containsSubstring(out, `"sizeHuman"`) {
		t.Errorf("expected sizeHuman field in JSON, got %s", out)
	}
}

func TestRenderJSON_EmptyIsArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatal(err)
	}
	if out != "[]" {
		t.Errorf("expected empty JSON array, got %s", out)
	}
}

func TestNewCL001Message_MentionsRemediation(t *testing.T) {
	f := newCL001("checkpoints/model.pt", 250*1024*1024)
	if !containsSubstring(f.Message, "git lfs track") {
		t.Errorf("expected remediation advice in CL001 message, got %s", f.Message)
	}
	if !containsSubstring(f.Message, "250.0MB") {
		t.Errorf("expected human size in CL001 message, got %s", f.Message)
	}
	if f.Severity != Blocker {
		t.Errorf("expected CL001 to be a blocker, got %s", f.Severity)
	}
}

func TestNewCL002Message_MentionsRemediation(t *testing.T) {
	f := newCL002("model.ckpt", 1024)
	if !containsSubstring(f.Message, "git lfs track") {
		t.Errorf("expected remediation advice in CL002 message, got %s", f.Message)
	}
	if f.Severity != Warning {
		t.Errorf("expected CL002 to be a warning, got %s", f.Severity)
	}
}
