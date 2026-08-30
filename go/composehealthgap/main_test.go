package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_UsageError(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{}, &out, &errBuf)
	if code != 2 {
		t.Errorf("expected exit code 2, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "usage:") {
		t.Errorf("expected usage message, got %q", errBuf.String())
	}
}

func TestRun_MissingFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/does-not-exist.yaml"}, &out, &errBuf)
	if code != 2 {
		t.Errorf("expected exit code 2, got %d", code)
	}
}

func TestRun_UnknownFlag(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/clean-multi-service.yaml", "--bogus"}, &out, &errBuf)
	if code != 2 {
		t.Errorf("expected exit code 2, got %d", code)
	}
}

func TestRun_NoServicesKeyIsUsageError(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/no-services-key.yaml"}, &out, &errBuf)
	if code != 2 {
		t.Errorf("expected exit code 2, got %d, stderr: %s", code, errBuf.String())
	}
}

func TestRun_CH001_ExitsOne(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/ch001-unwaited-healthcheck.yaml"}, &out, &errBuf)
	if code != 1 {
		t.Errorf("expected exit code 1, got %d, stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "CH001") {
		t.Errorf("expected CH001 in output, got: %s", out.String())
	}
}

func TestRun_Clean_ServiceHealthy_ExitsZero(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/clean-service-healthy.yaml"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("expected exit code 0, got %d, stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "No depends_on/healthcheck gaps found.") {
		t.Errorf("unexpected stdout: %s", out.String())
	}
}

func TestRun_CleanMultiService_ExitsZero(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/clean-multi-service.yaml"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("expected exit code 0, got %d, stderr: %s", code, errBuf.String())
	}
}

func TestRun_CH002_WarningOnlyExitsZero(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/ch002-no-healthcheck-backing-service.yaml"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("expected exit code 0 (warning only), got %d, stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "CH002") {
		t.Errorf("expected CH002 in output, got: %s", out.String())
	}
}

func TestRun_CH002_StrictExitsOne(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/ch002-no-healthcheck-backing-service.yaml", "--strict"}, &out, &errBuf)
	if code != 1 {
		t.Errorf("expected exit code 1 with --strict, got %d, stderr: %s", code, errBuf.String())
	}
}

func TestRun_JSONOutput(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/ch001-unwaited-healthcheck.yaml", "--json"}, &out, &errBuf)
	if code != 1 {
		t.Errorf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(out.String(), `"code": "CH001"`) {
		t.Errorf("expected JSON output with CH001, got: %s", out.String())
	}
}

func TestRun_DisabledHealthcheckTreatedAsNoHealthcheck(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/disabled-healthcheck.yaml"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("expected exit code 0 (CH002 warning only, not CH001), got %d, stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "CH002") {
		t.Errorf("expected CH002 in output since disabled healthcheck doesn't count, got: %s", out.String())
	}
}

func TestRun_DirectoryInput(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/dir-input"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("expected exit code 0, got %d, stderr: %s", code, errBuf.String())
	}
}
