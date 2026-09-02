package main

import (
	"strings"
	"testing"
)

// All secret-shaped values used below are obviously-fake, non-functional
// placeholders (e.g. "sk-thisisatestkeynotreal1234567890") chosen only to
// satisfy the regex-detection heuristics under test; none of them are, or
// resemble, any real credential.

func hasDetector(dets []Detection, id DetectorID) bool {
	for _, d := range dets {
		if d.ID == id {
			return true
		}
	}
	return false
}

func TestDetectLine_AuthorizationBearerHeader(t *testing.T) {
	cmd := `curl -H "Authorization: Bearer sk-thisisatestkeynotreal1234567890" https://api.example.com/v1/status`
	dets := DetectLine(cmd)
	if !hasDetector(dets, DetAuthHeader) {
		t.Fatalf("expected auth-header detection, got %+v", dets)
	}
}

func TestDetectLine_XApiKeyHeader(t *testing.T) {
	cmd := `curl -H "X-Api-Key: notarealapikey1234567890abcd" https://api.example.com/`
	dets := DetectLine(cmd)
	if !hasDetector(dets, DetAuthHeader) {
		t.Fatalf("expected auth-header detection for X-Api-Key, got %+v", dets)
	}
}

func TestDetectLine_ConnectionStringWithCreds(t *testing.T) {
	cmd := `psql "postgres://dbuser:notarealpassword123@db.example.com:5432/mydb"`
	dets := DetectLine(cmd)
	if !hasDetector(dets, DetConnString) {
		t.Fatalf("expected conn-string detection, got %+v", dets)
	}
}

func TestDetectLine_GitCloneWithEmbeddedToken(t *testing.T) {
	cmd := `git clone https://jay-tank:ghp_notarealtoken1234567890ABCDEF@github.com/jay-tank/privaterepo.git`
	dets := DetectLine(cmd)
	if !hasDetector(dets, DetGitCredURL) {
		t.Fatalf("expected git-cred-url detection, got %+v", dets)
	}
}

func TestDetectLine_ExportSecretVar(t *testing.T) {
	cmd := `export AWS_SECRET_ACCESS_KEY=notarealsecretvalue1234567890AB`
	dets := DetectLine(cmd)
	if !hasDetector(dets, DetSecretExport) {
		t.Fatalf("expected secret-export detection, got %+v", dets)
	}
}

func TestDetectLine_BareSecretAssignment(t *testing.T) {
	cmd := `API_TOKEN=notarealtoken98765`
	dets := DetectLine(cmd)
	if !hasDetector(dets, DetSecretExport) {
		t.Fatalf("expected secret-export detection for bare assignment, got %+v", dets)
	}
}

func TestDetectLine_PasswordFlagMysqlIdiom(t *testing.T) {
	cmd := `mysql -uroot -pNotARealPassword123`
	dets := DetectLine(cmd)
	if !hasDetector(dets, DetPasswordFlag) {
		t.Fatalf("expected password-flag detection, got %+v", dets)
	}
}

func TestDetectLine_LongPasswordFlag(t *testing.T) {
	cmd := `mycli --password=NotARealPassword123`
	dets := DetectLine(cmd)
	if !hasDetector(dets, DetPasswordFlag) {
		t.Fatalf("expected password-flag detection for --password=, got %+v", dets)
	}
}

func TestDetectLine_BareDashPDoesNotFalsePositive(t *testing.T) {
	// A trailing bare "-p" is mysql's interactive password-prompt idiom:
	// no literal value follows, so nothing should be flagged.
	cmd := `mysql -h localhost -u root -p`
	dets := DetectLine(cmd)
	if hasDetector(dets, DetPasswordFlag) {
		t.Fatalf("bare trailing -p must not be flagged, got %+v", dets)
	}
}

func TestDetectLine_PlaceholderValuesNotFlagged(t *testing.T) {
	cases := []string{
		`export API_TOKEN=changeme`,
		`export DB_PASSWORD=xxx`,
		`export SECRET_KEY=<your-secret-here>`,
		`export AUTH_TOKEN=$OTHER_VAR`,
	}
	for _, cmd := range cases {
		dets := DetectLine(cmd)
		if hasDetector(dets, DetSecretExport) {
			t.Errorf("expected no detection for placeholder-shaped value in %q, got %+v", cmd, dets)
		}
	}
}

func TestDetectLine_BenignCommandsNotFlagged(t *testing.T) {
	cases := []string{
		`cd /home/user/projects`,
		`ls -la`,
		`git status`,
		`npm install`,
		`export LOG_LEVEL=debug`,
		`export NODE_ENV=production`,
		`echo "hello world"`,
		`git commit -m "fix bug"`,
	}
	for _, cmd := range cases {
		dets := DetectLine(cmd)
		if len(dets) != 0 {
			t.Errorf("expected no detections for benign command %q, got %+v", cmd, dets)
		}
	}
}

func TestRedact_NeverPrintsFullSecret(t *testing.T) {
	secret := "sk-thisisatestkeynotreal1234567890"
	redacted := Redact(secret)
	if strings.Contains(redacted, secret) {
		t.Fatalf("redacted output must never contain the full secret: %q", redacted)
	}
	if !strings.HasSuffix(redacted, secret[len(secret)-4:]) {
		t.Errorf("expected redacted value to end with last 4 chars, got %q", redacted)
	}
	if strings.Count(redacted, "*") != len(secret)-4 {
		t.Errorf("expected redacted value to mask all but last 4 chars, got %q", redacted)
	}
}

func TestRedact_ShortSecretFullyMasked(t *testing.T) {
	redacted := Redact("abc")
	if redacted != "***" {
		t.Errorf("expected short secret fully masked, got %q", redacted)
	}
}
