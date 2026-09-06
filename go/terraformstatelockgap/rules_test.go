package main

import "testing"

func mustScan(t *testing.T, dir string) []Backend {
	t.Helper()
	backends, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir(%s): %v", dir, err)
	}
	return backends
}

func TestCheckS3NoLockIsBlocker(t *testing.T) {
	findings := Check(mustScan(t, "testdata/s3_no_lock"))
	if len(findings) != 1 || findings[0].Code != "TL001" || findings[0].Severity != Blocker {
		t.Fatalf("expected 1 TL001 blocker finding, got %+v", findings)
	}
}

func TestCheckS3DynamoDBIsClean(t *testing.T) {
	findings := Check(mustScan(t, "testdata/s3_dynamodb"))
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckS3UseLockfileIsClean(t *testing.T) {
	findings := Check(mustScan(t, "testdata/s3_use_lockfile"))
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckS3BothIsClean(t *testing.T) {
	findings := Check(mustScan(t, "testdata/s3_both"))
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckGCSNeverFlagged(t *testing.T) {
	findings := Check(mustScan(t, "testdata/gcs_clean"))
	if len(findings) != 0 {
		t.Fatalf("expected no findings for gcs backend, got %+v", findings)
	}
}

func TestCheckAzurermNeverFlagged(t *testing.T) {
	findings := Check(mustScan(t, "testdata/azurerm_clean"))
	if len(findings) != 0 {
		t.Fatalf("expected no findings for azurerm backend, got %+v", findings)
	}
}

func TestCheckConsulDefaultIsClean(t *testing.T) {
	findings := Check(mustScan(t, "testdata/consul_default"))
	if len(findings) != 0 {
		t.Fatalf("expected no findings for default consul locking, got %+v", findings)
	}
}

func TestCheckConsulLockTrueIsClean(t *testing.T) {
	findings := Check(mustScan(t, "testdata/consul_locktrue"))
	if len(findings) != 0 {
		t.Fatalf("expected no findings for lock = true, got %+v", findings)
	}
}

func TestCheckConsulLockFalseIsBlocker(t *testing.T) {
	findings := Check(mustScan(t, "testdata/consul_lockfalse"))
	if len(findings) != 1 || findings[0].Code != "TL001" || findings[0].Severity != Blocker {
		t.Fatalf("expected 1 TL001 blocker finding, got %+v", findings)
	}
}

func TestCheckLocalBackendIsWarn(t *testing.T) {
	findings := Check(mustScan(t, "testdata/local_backend"))
	if len(findings) != 1 || findings[0].Code != "TL002" || findings[0].Severity != Warn {
		t.Fatalf("expected 1 TL002 warn finding, got %+v", findings)
	}
}

func TestCheckNoBackendIsClean(t *testing.T) {
	findings := Check(mustScan(t, "testdata/no_backend"))
	if len(findings) != 0 {
		t.Fatalf("expected no findings when no backend block exists, got %+v", findings)
	}
}
