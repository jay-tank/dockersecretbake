package main

import "testing"

func TestScanWorkflowFileFlagsSecretBuildArg(t *testing.T) {
	path := t.TempDir() + "/build.yml"
	if err := writeFile(path, "      - run: docker build --build-arg NPM_AUTH_TOKEN=${{ secrets.NPM_TOKEN }} -t app .\n"); err != nil {
		t.Fatal(err)
	}
	findings, err := ScanWorkflowFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].Code != "LL004" {
		t.Fatalf("expected one LL004, got %+v", findings)
	}
	if findings[0].Severity != Warning {
		t.Errorf("expected warning severity, got %s", findings[0].Severity)
	}
}

func TestScanWorkflowFileIgnoresNonSecretBuildArg(t *testing.T) {
	path := t.TempDir() + "/build.yml"
	if err := writeFile(path, "      - run: docker build --build-arg NODE_ENV=production -t app .\n"); err != nil {
		t.Fatal(err)
	}
	findings, err := ScanWorkflowFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings for non-secret build-arg, got %+v", findings)
	}
}

func TestFindWorkflowFilesNoWorkflowsDir(t *testing.T) {
	files, err := FindWorkflowFiles(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("expected no workflow files, got %v", files)
	}
}
