package main

import "testing"

func evalDockerfile(t *testing.T, raw string) []Finding {
	t.Helper()
	// Reuse ParseFile via a temp file for realistic continuation handling.
	path := t.TempDir() + "/Dockerfile"
	if err := writeFile(path, raw); err != nil {
		t.Fatal(err)
	}
	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return Evaluate(instructions)
}

func TestLL001ArgUsedInRun(t *testing.T) {
	findings := evalDockerfile(t, `FROM alpine
ARG API_TOKEN
RUN echo $API_TOKEN >> /out
`)
	if len(findings) != 1 || findings[0].Code != "LL001" {
		t.Fatalf("expected one LL001, got %+v", findings)
	}
	if findings[0].Severity != Blocker {
		t.Errorf("expected blocker severity, got %s", findings[0].Severity)
	}
}

func TestLL001NotFlaggedWithSecretMount(t *testing.T) {
	findings := evalDockerfile(t, `FROM alpine
ARG API_TOKEN
RUN --mount=type=secret,id=api_token echo $API_TOKEN >> /out
`)
	for _, f := range findings {
		if f.Code == "LL001" {
			t.Fatalf("did not expect LL001 with secret mount, got %+v", findings)
		}
	}
}

func TestLL001NotFlaggedAcrossStages(t *testing.T) {
	findings := evalDockerfile(t, `FROM alpine AS build
ARG API_TOKEN
FROM alpine
RUN echo $API_TOKEN >> /out
`)
	for _, f := range findings {
		if f.Code == "LL001" {
			t.Fatalf("did not expect LL001 across stage boundary, got %+v", findings)
		}
	}
}

func TestLL001BareArgNotFlagged(t *testing.T) {
	findings := evalDockerfile(t, `FROM alpine
ARG NODE_ENV
RUN echo $NODE_ENV
`)
	if len(findings) != 0 {
		t.Fatalf("expected no findings for non-secret ARG name, got %+v", findings)
	}
}

func TestLL002EnvSecretName(t *testing.T) {
	findings := evalDockerfile(t, `FROM alpine
ENV DB_PASSWORD=hunter2reallylong123
`)
	if len(findings) != 1 || findings[0].Code != "LL002" {
		t.Fatalf("expected one LL002, got %+v", findings)
	}
}

func TestLL002EnvSecretShapedValue(t *testing.T) {
	findings := evalDockerfile(t, `FROM alpine
ENV SOME_CONFIG=ghp_AbCdEf1234567890AbCdEf1234567890
`)
	if len(findings) != 1 || findings[0].Code != "LL002" {
		t.Fatalf("expected one LL002 for secret-shaped literal, got %+v", findings)
	}
}

func TestLL002NotFlaggedForVarReference(t *testing.T) {
	findings := evalDockerfile(t, `FROM alpine
ARG DB_PASSWORD
ENV DB_PASSWORD=$DB_PASSWORD
`)
	for _, f := range findings {
		if f.Code == "LL002" {
			t.Fatalf("did not expect LL002 for pure var reference, got %+v", findings)
		}
	}
}

func TestLL002NotFlaggedForPlaceholder(t *testing.T) {
	findings := evalDockerfile(t, `FROM alpine
ENV DB_PASSWORD=changeme
`)
	for _, f := range findings {
		if f.Code == "LL002" {
			t.Fatalf("did not expect LL002 for placeholder value, got %+v", findings)
		}
	}
}

func TestLL003EchoToFileWarns(t *testing.T) {
	findings := evalDockerfile(t, `FROM alpine
RUN echo $SOME_TOKEN > /tmp/out
`)
	found := false
	for _, f := range findings {
		if f.Code == "LL003" {
			found = true
			if f.Severity != Warning {
				t.Errorf("expected warning severity, got %s", f.Severity)
			}
		}
	}
	if !found {
		t.Fatalf("expected LL003, got %+v", findings)
	}
}

func TestLL003NotDuplicatedWithLL001(t *testing.T) {
	findings := evalDockerfile(t, `FROM alpine
ARG API_TOKEN
RUN echo $API_TOKEN > /tmp/out
`)
	ll001, ll003 := 0, 0
	for _, f := range findings {
		switch f.Code {
		case "LL001":
			ll001++
		case "LL003":
			ll003++
		}
	}
	if ll001 != 1 || ll003 != 0 {
		t.Fatalf("expected exactly one LL001 and no duplicate LL003, got ll001=%d ll003=%d (%+v)", ll001, ll003, findings)
	}
}

func TestCleanDockerfileNoFindings(t *testing.T) {
	findings := evalDockerfile(t, `FROM alpine
ARG NODE_ENV=production
RUN echo building
ENV NODE_ENV=production
`)
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}
