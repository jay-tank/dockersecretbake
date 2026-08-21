package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
	return path
}

func TestScanRetryGoFixedDelay(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "github.com/avast/retry-go/v4"

func f() error {
	return retry.Do(
		func() error { return nil },
		retry.Attempts(5),
	)
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1: %+v", len(cs), cs)
	}
	c := cs[0]
	if c.Kind != KindRetryGo {
		t.Errorf("kind: got %q", c.Kind)
	}
	if c.HasBackoff {
		t.Error("expected HasBackoff false (no DelayType at all)")
	}
	if !c.HasCap {
		t.Error("expected HasCap true (Attempts(5))")
	}
}

func TestScanRetryGoBackoffNoJitter(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "github.com/avast/retry-go/v4"

func f() error {
	return retry.Do(
		func() error { return nil },
		retry.DelayType(retry.BackoffDelay),
		retry.Attempts(5),
	)
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1", len(cs))
	}
	c := cs[0]
	if !c.HasBackoff {
		t.Error("expected HasBackoff true")
	}
	if c.HasJitter {
		t.Error("expected HasJitter false")
	}
}

func TestScanRetryGoBackoffWithJitter(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "github.com/avast/retry-go/v4"

func f() error {
	return retry.Do(
		func() error { return nil },
		retry.DelayType(retry.CombineDelay(retry.BackoffDelay, retry.RandomDelay)),
		retry.Attempts(5),
	)
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1", len(cs))
	}
	c := cs[0]
	if !c.HasBackoff || !c.HasJitter {
		t.Errorf("expected backoff+jitter true, got %+v", c)
	}
	if c.HasCap != true {
		t.Error("expected HasCap true")
	}
}

func TestScanRetryGoUnboundedAttempts(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "github.com/avast/retry-go/v4"

func f() error {
	return retry.Do(
		func() error { return nil },
		retry.DelayType(retry.CombineDelay(retry.BackoffDelay, retry.RandomDelay)),
		retry.Attempts(0),
	)
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1", len(cs))
	}
	if !cs[0].CapUnbounded {
		t.Error("expected CapUnbounded true for Attempts(0)")
	}
}

func TestScanRetryGoNoAttemptsUsesSafeDefault(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "github.com/avast/retry-go/v4"

func f() error {
	return retry.Do(
		func() error { return nil },
		retry.DelayType(retry.CombineDelay(retry.BackoffDelay, retry.RandomDelay)),
	)
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1", len(cs))
	}
	c := cs[0]
	if c.HasCap {
		t.Error("expected HasCap false (no Attempts() call at all)")
	}
	if !c.CapDefaultSafe {
		t.Error("expected CapDefaultSafe true (retry-go defaults Attempts to 10)")
	}
}

func TestScanRetryableHTTPFixedWait(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import (
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

func f() *retryablehttp.Client {
	client := retryablehttp.NewClient()
	client.RetryWaitMin = 2 * time.Second
	client.RetryWaitMax = 2 * time.Second
	client.RetryMax = 5
	return client
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1: %+v", len(cs), cs)
	}
	c := cs[0]
	if c.Kind != KindRetryableHTTP {
		t.Errorf("kind: got %q", c.Kind)
	}
	if c.HasBackoff {
		t.Error("expected HasBackoff false (RetryWaitMin == RetryWaitMax)")
	}
	if !c.HasCap {
		t.Error("expected HasCap true (RetryMax == 5)")
	}
}

func TestScanRetryableHTTPGrowingWaitRange(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import (
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

func f() *retryablehttp.Client {
	client := retryablehttp.NewClient()
	client.RetryWaitMin = 1 * time.Second
	client.RetryWaitMax = 30 * time.Second
	client.RetryMax = 4
	return client
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1", len(cs))
	}
	if !cs[0].HasBackoff {
		t.Error("expected HasBackoff true (min != max)")
	}
}

func TestScanRetryableHTTPCompositeLiteral(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import (
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

var client = &retryablehttp.Client{
	RetryWaitMin: 1 * time.Second,
	RetryWaitMax: 1 * time.Second,
	RetryMax:     3,
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1: %+v", len(cs), cs)
	}
	if cs[0].HasBackoff {
		t.Error("expected HasBackoff false for equal min/max composite literal")
	}
}

func TestScanRetryableHTTPMissingRetryMaxUsesSafeDefault(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "github.com/hashicorp/go-retryablehttp"

func f() *retryablehttp.Client {
	client := retryablehttp.NewClient()
	return client
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1", len(cs))
	}
	c := cs[0]
	if c.HasCap {
		t.Error("expected HasCap false (no RetryMax assignment seen)")
	}
	if !c.CapDefaultSafe {
		t.Error("expected CapDefaultSafe true (go-retryablehttp defaults RetryMax to 4)")
	}
}

func TestScanHandRolledLoopFixedSleep(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "time"

func f() {
	for i := 0; i < 5; i++ {
		time.Sleep(500 * time.Millisecond)
	}
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1: %+v", len(cs), cs)
	}
	c := cs[0]
	if c.Kind != KindHandRolled {
		t.Errorf("kind: got %q", c.Kind)
	}
	if c.HasBackoff {
		t.Error("expected HasBackoff false (constant sleep every iteration)")
	}
}

func TestScanHandRolledLoopGrowingSleepNotFlagged(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "time"

func f() {
	for i := 0; i < 5; i++ {
		time.Sleep(time.Duration(i+1) * 250 * time.Millisecond)
	}
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 0 {
		t.Fatalf("got %d constructs, want 0 (sleep duration references loop variable): %+v", len(cs), cs)
	}
}

func TestScanGRPCRetryPolicyNoBackoff(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "svc.json", `{
  "retryPolicy": {
    "MaxAttempts": 5,
    "BackoffMultiplier": 1.0
  }
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1: %+v", len(cs), cs)
	}
	c := cs[0]
	if c.Kind != KindGRPCPolicy {
		t.Errorf("kind: got %q", c.Kind)
	}
	if c.HasBackoff {
		t.Error("expected HasBackoff false (BackoffMultiplier == 1.0)")
	}
	if !c.HasCap {
		t.Error("expected HasCap true (MaxAttempts == 5)")
	}
}

func TestScanGRPCRetryPolicySafe(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "svc.json", `{
  "retryPolicy": {
    "MaxAttempts": 5,
    "BackoffMultiplier": 2.0
  }
}
`)
	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1", len(cs))
	}
	if !cs[0].HasBackoff {
		t.Error("expected HasBackoff true (BackoffMultiplier == 2.0)")
	}
}

func TestScanDirIgnoresVendorAndNodeModules(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "vendor"), 0o755)
	os.MkdirAll(filepath.Join(dir, "node_modules"), 0o755)
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	writeFile(t, filepath.Join(dir, "vendor"), "v.go", `retry.Do(func() error { return nil }, retry.Attempts(5))`)
	writeFile(t, filepath.Join(dir, "node_modules"), "n.go", `retry.Do(func() error { return nil }, retry.Attempts(5))`)
	writeFile(t, filepath.Join(dir, ".git"), "g.go", `retry.Do(func() error { return nil }, retry.Attempts(5))`)
	writeFile(t, dir, "real.go", `package main

import "github.com/avast/retry-go/v4"

func f() error {
	return retry.Do(func() error { return nil }, retry.Attempts(5))
}
`)

	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d constructs, want 1 (vendor/node_modules/.git should be skipped): %+v", len(cs), cs)
	}
}

func TestScanTestdataFixtures(t *testing.T) {
	cs, err := ScanDir("testdata")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 2 {
		t.Fatalf("got %d constructs, want 2: %+v", len(cs), cs)
	}

	findings := Evaluate(cs)
	if findCode(findings, "RS001") != nil || findCode(findings, "RS002") != nil {
		t.Errorf("testdata fixtures should only trip RS003, got %+v", findings)
	}
	if findCode(findings, "RS003") == nil {
		t.Errorf("expected RS003 warning, got %+v", findings)
	}
}

func TestScanFileIgnoresUnknownExtension(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "notes.txt", `retry.Do(func() error { return nil }, retry.Attempts(5))`)

	cs, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cs) != 0 {
		t.Fatalf("got %d constructs, want 0", len(cs))
	}
}
