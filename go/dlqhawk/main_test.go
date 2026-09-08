package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRun_UsageError(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_BadDir(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "/nonexistent/dir/xyz"}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_CleanExitsZero(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(`resource "aws_sqs_queue" "orders" {
  name = "orders"
  redrive_policy = jsonencode({ deadLetterTargetArn = "arn", maxReceiveCount = 5 })
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := run([]string{"check", dir}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stdout=%s stderr=%s", code, out.String(), errBuf.String())
	}
}

func TestRun_BlockerExitsOne(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(`resource "aws_sqs_queue" "orders" {
  name = "orders"
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := run([]string{"check", dir}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d, stdout=%s", code, out.String())
	}
}

func TestRun_WarnOnlyExitsZeroWithoutStrict(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "consumer.py"), []byte(`msg = c.poll(1.0)
try:
    process(msg.value())
except Exception as e:
    print(e)
`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := run([]string{"check", dir}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0 without --strict, got %d", code)
	}

	var out2, errBuf2 bytes.Buffer
	code2 := run([]string{"check", dir, "--strict"}, &out2, &errBuf2)
	if code2 != 1 {
		t.Fatalf("expected exit 1 with --strict, got %d", code2)
	}
}

func TestRun_JSONFlag(t *testing.T) {
	dir := t.TempDir()
	var out, errBuf bytes.Buffer
	code := run([]string{"check", dir, "--json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if out.String() == "" || out.String()[0] != '[' {
		t.Errorf("expected JSON array output, got %q", out.String())
	}
}
