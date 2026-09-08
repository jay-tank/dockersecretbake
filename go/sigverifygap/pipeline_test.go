package main

import "testing"

func TestCheckPipelineFile_FlagsUnverifiedDockerPush(t *testing.T) {
	content := []byte("jobs:\n  x:\n    steps:\n      - run: docker push registry.example.com/app:1\n")
	findings, err := CheckPipelineFile(".github/workflows/deploy.yml", content, &IgnoreList{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	if findings[0].Code != "SV001" || findings[0].Severity != Blocker {
		t.Fatalf("unexpected finding: %+v", findings[0])
	}
}

func TestCheckPipelineFile_CosignVerifyAnywhereSuppresses(t *testing.T) {
	content := []byte("jobs:\n  x:\n    steps:\n      - run: docker push registry.example.com/app:1\n      - run: cosign verify registry.example.com/app:1\n")
	findings, err := CheckPipelineFile(".github/workflows/deploy.yml", content, &IgnoreList{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings, got %d: %+v", len(findings), findings)
	}
}

func TestCheckPipelineFile_InlineIgnoreMarkerSuppresses(t *testing.T) {
	content := []byte("jobs:\n  x:\n    steps:\n      - run: docker run --rm app:latest echo hi # sigverifygap:ignore\n")
	findings, err := CheckPipelineFile(".github/workflows/deploy.yml", content, &IgnoreList{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings due to inline ignore marker, got %d: %+v", len(findings), findings)
	}
}

func TestCheckPipelineFile_IgnoreListPatternSuppresses(t *testing.T) {
	content := []byte("jobs:\n  x:\n    steps:\n      - run: docker push registry.example.com/app:1\n")
	ignores := &IgnoreList{patterns: []string{"deploy.yml"}}
	findings, err := CheckPipelineFile(".github/workflows/deploy.yml", content, ignores)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings due to path ignore pattern, got %d: %+v", len(findings), findings)
	}
}

func TestCheckPipelineFile_NoTriggerKeywordsIsClean(t *testing.T) {
	content := []byte("jobs:\n  x:\n    steps:\n      - run: go test ./...\n")
	findings, err := CheckPipelineFile(".github/workflows/ci.yml", content, &IgnoreList{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings, got %d: %+v", len(findings), findings)
	}
}

func TestIsGithubWorkflowPath(t *testing.T) {
	cases := map[string]bool{
		".github/workflows/deploy.yml":  true,
		".github/workflows/deploy.yaml": true,
		".github/workflows/deploy.txt":  false,
		"github/workflows/deploy.yml":   false,
		"k8s/deployment.yaml":           false,
	}
	for path, want := range cases {
		if got := IsGithubWorkflowPath(path); got != want {
			t.Errorf("IsGithubWorkflowPath(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestIsGitlabCIPath(t *testing.T) {
	cases := map[string]bool{
		".gitlab-ci.yml":        true,
		"sub/.gitlab-ci.yml":    true,
		".gitlab-ci.yaml":       false,
		"gitlab-ci.yml":         false,
	}
	for path, want := range cases {
		if got := IsGitlabCIPath(path); got != want {
			t.Errorf("IsGitlabCIPath(%q) = %v, want %v", path, got, want)
		}
	}
}
