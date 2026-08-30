package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestRunUsageError exercises the in-process usage-error path (exit code 2)
// without needing a built binary.
func TestRunUsageError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if stderr.Len() == 0 {
		t.Fatal("expected usage message on stderr")
	}
}

func TestRunMissingGoFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--iac", "testdata/tf"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

// buildBinary compiles the real sqsvisibilitygap binary once for the
// integration tests below and returns its path.
func buildBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	binPath := filepath.Join(dir, "sqsvisibilitygap")
	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return binPath
}

func runBinary(t *testing.T, bin string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	exitCode = 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("failed to run binary: %v", err)
		}
	}
	return outBuf.String(), errBuf.String(), exitCode
}

// TestIntegrationSV001Mismatch covers scenario (a): consumer processing
// budget exceeds the queue's declared VisibilityTimeout.
func TestIntegrationSV001Mismatch(t *testing.T) {
	bin := buildBinary(t)
	stdout, _, code := runBinary(t, bin, "--iac", "testdata/tf/queues.tf", "--go", "testdata/go/consumers.go")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (SV001 present); stdout:\n%s", code, stdout)
	}
	if !contains(stdout, "SV001") {
		t.Errorf("expected SV001 in output:\n%s", stdout)
	}
	if !contains(stdout, `queue "orders"`) {
		t.Errorf("expected orders queue mentioned in output:\n%s", stdout)
	}
}

// TestIntegrationCleanMatch covers scenario (b): consumer budget within the
// queue's declared VisibilityTimeout, isolated from the SV001 fixture so the
// overall exit code reflects only the clean pair.
func TestIntegrationCleanMatch(t *testing.T) {
	bin := buildBinary(t)
	stdout, _, code := runBinary(t, bin, "--iac", "testdata/cfn/template.json", "--go", "testdata/go/consumers.go")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout:\n%s", code, stdout)
	}
	if !contains(stdout, "CLEAN MATCHES") {
		t.Errorf("expected clean matches section:\n%s", stdout)
	}
	if !contains(stdout, `queue "PaymentsQueue"`) {
		t.Errorf("expected PaymentsQueue mentioned in output:\n%s", stdout)
	}
}

// TestIntegrationSV002LowVisibilityNoSignal covers scenario (c): a low
// VisibilityTimeout queue with no processing-time signal in the consumer.
func TestIntegrationSV002LowVisibilityNoSignal(t *testing.T) {
	bin := buildBinary(t)

	dir := t.TempDir()
	tfPath := filepath.Join(dir, "dlq.tf")
	if err := os.WriteFile(tfPath, []byte(`resource "aws_sqs_queue" "orders_dlq" {
  name                       = "orders-queue-dlq"
  visibility_timeout_seconds = 10
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, _, code := runBinary(t, bin, "--iac", tfPath, "--go", "testdata/go/consumers.go")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (SV002 alone does not fail without --strict); stdout:\n%s", code, stdout)
	}
	if !contains(stdout, "SV002") {
		t.Errorf("expected SV002 in output:\n%s", stdout)
	}

	// --strict promotes SV002 to a failing exit code.
	_, _, strictCode := runBinary(t, bin, "--iac", tfPath, "--go", "testdata/go/consumers.go", "--strict")
	if strictCode != 1 {
		t.Fatalf("--strict exit code = %d, want 1", strictCode)
	}
}

// TestIntegrationUnmatched covers scenario (d): a queue and a consumer that
// cannot be cross-referenced, verifying the explicit "0 queue/consumer
// pairs matched" message.
func TestIntegrationUnmatched(t *testing.T) {
	bin := buildBinary(t)

	dir := t.TempDir()
	tfPath := filepath.Join(dir, "isolated.tf")
	if err := os.WriteFile(tfPath, []byte(`resource "aws_sqs_queue" "isolated" {
  name                       = "completely-isolated-queue-name-xyz"
  visibility_timeout_seconds = 30
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	goPath := filepath.Join(dir, "consumer.go")
	if err := os.WriteFile(goPath, []byte(`package fixtures

import "context"

func worker(client interface{ ReceiveMessage(context.Context, *ReceiveMessageInput) }) {
	ctx := context.Background()
	client.ReceiveMessage(ctx, &ReceiveMessageInput{QueueUrl: strp("https://sqs.example.com/acct/unrelated-other-queue")})
}

type ReceiveMessageInput struct {
	QueueUrl *string
}

func strp(s string) *string { return &s }
`), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, _, code := runBinary(t, bin, "--iac", tfPath, "--go", goPath)

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (unmatched is not an error); stdout:\n%s", code, stdout)
	}
	if !contains(stdout, "0 queue/consumer pairs matched") {
		t.Errorf("expected explicit zero-pairs-matched message, got:\n%s", stdout)
	}
	if !contains(stdout, "UNMATCHED QUEUES") {
		t.Errorf("expected unmatched queues section, got:\n%s", stdout)
	}
	if !contains(stdout, "UNMATCHED CONSUMERS") {
		t.Errorf("expected unmatched consumers section, got:\n%s", stdout)
	}
}

func TestIntegrationJSONOutput(t *testing.T) {
	bin := buildBinary(t)
	stdout, _, code := runBinary(t, bin, "--iac", "testdata/cfn/template.json", "--go", "testdata/go/consumers.go", "--json")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout:\n%s", code, stdout)
	}
	if !contains(stdout, `"pairs"`) {
		t.Errorf("expected JSON output with pairs key:\n%s", stdout)
	}
}
