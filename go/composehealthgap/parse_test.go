package main

import "testing"

func TestParseCompose_ShortFormDependsOn(t *testing.T) {
	c, err := ParseCompose([]byte(`
services:
  db:
    image: postgres:16
  api:
    image: myapp/api:1.0
    depends_on:
      - db
`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	api := findService(t, c, "api")
	if len(api.DependsOn) != 1 {
		t.Fatalf("expected 1 dependency, got %d", len(api.DependsOn))
	}
	dep := api.DependsOn[0]
	if dep.Name != "db" || dep.Condition != ConditionStarted || !dep.ShortForm {
		t.Errorf("unexpected dependency: %+v", dep)
	}
}

func TestParseCompose_LongFormDependsOn(t *testing.T) {
	c, err := ParseCompose([]byte(`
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
`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	api := findService(t, c, "api")
	if len(api.DependsOn) != 1 {
		t.Fatalf("expected 1 dependency, got %d", len(api.DependsOn))
	}
	dep := api.DependsOn[0]
	if dep.Name != "db" || dep.Condition != ConditionHealthy || dep.ShortForm {
		t.Errorf("unexpected dependency: %+v", dep)
	}

	db := findService(t, c, "db")
	if !db.HasHealthcheck {
		t.Errorf("expected db to have a healthcheck")
	}
}

func TestParseCompose_LongFormExplicitServiceStarted(t *testing.T) {
	c, err := ParseCompose([]byte(`
services:
  db:
    image: postgres:16
  api:
    image: myapp/api:1.0
    depends_on:
      db:
        condition: service_started
`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	api := findService(t, c, "api")
	dep := api.DependsOn[0]
	if dep.Condition != ConditionStarted || dep.ShortForm {
		t.Errorf("unexpected dependency: %+v", dep)
	}
}

func TestParseCompose_DisabledHealthcheckNotCounted(t *testing.T) {
	c, err := ParseCompose([]byte(`
services:
  db:
    image: postgres:16
    healthcheck:
      disable: true
`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	db := findService(t, c, "db")
	if db.HasHealthcheck {
		t.Errorf("expected disabled healthcheck to not count as having a healthcheck")
	}
}

func TestParseCompose_EmptyHealthcheckBlockCounts(t *testing.T) {
	c, err := ParseCompose([]byte(`
services:
  db:
    image: postgres:16
    healthcheck: {}
`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	db := findService(t, c, "db")
	if !db.HasHealthcheck {
		t.Errorf("expected an explicitly-present empty healthcheck block to count")
	}
}

func TestParseCompose_NoHealthcheck(t *testing.T) {
	c, err := ParseCompose([]byte(`
services:
  cache:
    image: redis:7
`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cache := findService(t, c, "cache")
	if cache.HasHealthcheck {
		t.Errorf("expected no healthcheck")
	}
}

func TestParseCompose_NoServicesKeyIsError(t *testing.T) {
	_, err := ParseCompose([]byte(`
version: "3.9"
networks:
  default: {}
`))
	if err == nil {
		t.Fatal("expected error for missing services: key")
	}
}

func TestParseCompose_EmptyServicesIsNotError(t *testing.T) {
	c, err := ParseCompose([]byte(`
services: {}
`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(c.Services) != 0 {
		t.Errorf("expected 0 services, got %d", len(c.Services))
	}
}

func TestParseCompose_InvalidYAML(t *testing.T) {
	_, err := ParseCompose([]byte("services: [this is not a map"))
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestParseCompose_DependsOnUnknownShape(t *testing.T) {
	_, err := ParseCompose([]byte(`
services:
  api:
    image: myapp/api:1.0
    depends_on: "db"
`))
	if err == nil {
		t.Fatal("expected error for depends_on as a bare scalar")
	}
}

func findService(t *testing.T, c *Compose, name string) Service {
	t.Helper()
	for _, s := range c.Services {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("service %q not found", name)
	return Service{}
}
