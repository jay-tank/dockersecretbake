package main

import "testing"

func mustParse(t *testing.T, yaml string) *Compose {
	t.Helper()
	c, err := ParseCompose([]byte(yaml))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	return c
}

func TestCheckCompose_CH001_ShortForm(t *testing.T) {
	c := mustParse(t, `
services:
  db:
    image: postgres:16
    healthcheck:
      test: ["CMD-SHELL", "pg_isready"]
  api:
    image: myapp/api:1.0
    depends_on:
      - db
`)
	findings := CheckCompose(c)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	if findings[0].Code != "CH001" || findings[0].Severity != Blocker {
		t.Errorf("unexpected finding: %+v", findings[0])
	}
}

func TestCheckCompose_CH001_ExplicitServiceStarted(t *testing.T) {
	c := mustParse(t, `
services:
  db:
    image: postgres:16
    healthcheck:
      test: ["CMD-SHELL", "pg_isready"]
  api:
    image: myapp/api:1.0
    depends_on:
      db:
        condition: service_started
`)
	findings := CheckCompose(c)
	if len(findings) != 1 || findings[0].Code != "CH001" {
		t.Fatalf("expected 1 CH001 finding, got %+v", findings)
	}
}

func TestCheckCompose_CH001_CompletedSuccessfully(t *testing.T) {
	c := mustParse(t, `
services:
  db:
    image: postgres:16
    healthcheck:
      test: ["CMD-SHELL", "pg_isready"]
  api:
    image: myapp/api:1.0
    depends_on:
      db:
        condition: service_completed_successfully
`)
	findings := CheckCompose(c)
	if len(findings) != 1 || findings[0].Code != "CH001" {
		t.Fatalf("expected 1 CH001 finding, got %+v", findings)
	}
}

func TestCheckCompose_Clean_ServiceHealthy(t *testing.T) {
	c := mustParse(t, `
services:
  db:
    image: postgres:16
    healthcheck:
      test: ["CMD-SHELL", "pg_isready"]
  api:
    image: myapp/api:1.0
    depends_on:
      db:
        condition: service_healthy
`)
	findings := CheckCompose(c)
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckCompose_CH002_BackingServiceNoHealthcheck(t *testing.T) {
	c := mustParse(t, `
services:
  cache:
    image: redis:7
  api:
    image: myapp/api:1.0
    depends_on:
      - cache
`)
	findings := CheckCompose(c)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	if findings[0].Code != "CH002" || findings[0].Severity != Warning {
		t.Errorf("unexpected finding: %+v", findings[0])
	}
}

func TestCheckCompose_NoFindingForNonBackingServiceWithoutHealthcheck(t *testing.T) {
	c := mustParse(t, `
services:
  sidecar:
    image: myapp/log-shipper:1.0
  api:
    image: myapp/api:1.0
    depends_on:
      - sidecar
`)
	findings := CheckCompose(c)
	if len(findings) != 0 {
		t.Fatalf("expected no findings for a non-backing-service dependency, got %+v", findings)
	}
}

func TestCheckCompose_DisabledHealthcheckTreatedAsNoHealthcheck(t *testing.T) {
	c := mustParse(t, `
services:
  db:
    image: postgres:16
    healthcheck:
      disable: true
  api:
    image: myapp/api:1.0
    depends_on:
      db:
        condition: service_healthy
`)
	findings := CheckCompose(c)
	if len(findings) != 1 || findings[0].Code != "CH002" {
		t.Fatalf("expected CH002 (disabled healthcheck = no healthcheck), got %+v", findings)
	}
}

func TestCheckCompose_UnknownDependencySkipped(t *testing.T) {
	c := mustParse(t, `
services:
  api:
    image: myapp/api:1.0
    depends_on:
      - external-service-defined-elsewhere
`)
	findings := CheckCompose(c)
	if len(findings) != 0 {
		t.Fatalf("expected no findings for an unresolvable dependency, got %+v", findings)
	}
}

func TestLooksLikeBackingService(t *testing.T) {
	cases := map[string]bool{
		"postgres:16":             true,
		"library/postgres:16":     true,
		"mysql:8":                 true,
		"mariadb:11":              true,
		"redis:7-alpine":          true,
		"mongo:7":                 true,
		"rabbitmq:3-management":   true,
		"elasticsearch:8.15.0":    true,
		"confluentinc/cp-kafka:7": true,
		"myapp/api:1.0":           false,
		"nginx:1.27":              false,
		"":                        false,
	}
	for image, want := range cases {
		if got := looksLikeBackingService(image); got != want {
			t.Errorf("looksLikeBackingService(%q) = %v, want %v", image, got, want)
		}
	}
}
