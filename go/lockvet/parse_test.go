package main

import "testing"

func TestScanDirS3NoLock(t *testing.T) {
	backends, err := ScanDir("testdata/s3_no_lock")
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(backends) != 1 {
		t.Fatalf("expected 1 backend, got %d", len(backends))
	}
	b := backends[0]
	if b.Type != "s3" {
		t.Errorf("expected type s3, got %q", b.Type)
	}
	if b.DynamoDBTable != "" {
		t.Errorf("expected no dynamodb_table, got %q", b.DynamoDBTable)
	}
	if b.UseLockfile != "" {
		t.Errorf("expected no use_lockfile, got %q", b.UseLockfile)
	}
	if b.Line != 1 {
		t.Errorf("expected line 1, got %d", b.Line)
	}
}

func TestScanDirS3DynamoDB(t *testing.T) {
	backends, err := ScanDir("testdata/s3_dynamodb")
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(backends) != 1 {
		t.Fatalf("expected 1 backend, got %d", len(backends))
	}
	if backends[0].DynamoDBTable != "terraform-locks" {
		t.Errorf("expected dynamodb_table terraform-locks, got %q", backends[0].DynamoDBTable)
	}
}

func TestScanDirS3UseLockfile(t *testing.T) {
	backends, err := ScanDir("testdata/s3_use_lockfile")
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(backends) != 1 {
		t.Fatalf("expected 1 backend, got %d", len(backends))
	}
	if backends[0].UseLockfile != "true" {
		t.Errorf("expected use_lockfile true, got %q", backends[0].UseLockfile)
	}
}

func TestScanDirConsulLockFalse(t *testing.T) {
	backends, err := ScanDir("testdata/consul_lockfalse")
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(backends) != 1 {
		t.Fatalf("expected 1 backend, got %d", len(backends))
	}
	if backends[0].LockAttr != "false" {
		t.Errorf("expected lock false, got %q", backends[0].LockAttr)
	}
}

func TestScanDirNoBackend(t *testing.T) {
	backends, err := ScanDir("testdata/no_backend")
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(backends) != 0 {
		t.Fatalf("expected 0 backends, got %d", len(backends))
	}
}

func TestScanDirMissingDir(t *testing.T) {
	_, err := ScanDir("testdata/does-not-exist")
	if err == nil {
		t.Fatal("expected error for missing directory")
	}
}
