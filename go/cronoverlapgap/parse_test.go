package main

import "testing"

func TestParseCronJobs_BasicFields(t *testing.T) {
	data := []byte(`
apiVersion: batch/v1
kind: CronJob
metadata:
  name: backup
  namespace: ops
spec:
  schedule: "*/5 * * * *"
  concurrencyPolicy: Forbid
  jobTemplate:
    spec:
      activeDeadlineSeconds: 300
      template:
        spec:
          containers:
          - name: backup
            image: busybox
`)
	jobs, err := ParseCronJobs(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("got %d jobs, want 1", len(jobs))
	}
	cj := jobs[0]
	if cj.Name != "backup" || cj.Namespace != "ops" {
		t.Errorf("got name=%q namespace=%q", cj.Name, cj.Namespace)
	}
	if cj.Schedule != "*/5 * * * *" {
		t.Errorf("got schedule %q", cj.Schedule)
	}
	if cj.ConcurrencyPolicy != "Forbid" {
		t.Errorf("got concurrencyPolicy %q", cj.ConcurrencyPolicy)
	}
	if cj.ActiveDeadlineSeconds == nil || *cj.ActiveDeadlineSeconds != 300 {
		t.Errorf("got activeDeadlineSeconds %v", cj.ActiveDeadlineSeconds)
	}
}

func TestParseCronJobs_DefaultNamespace(t *testing.T) {
	data := []byte(`
apiVersion: batch/v1
kind: CronJob
metadata:
  name: nons
spec:
  schedule: "0 0 * * *"
  jobTemplate:
    spec: {}
`)
	jobs, err := ParseCronJobs(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 1 || jobs[0].Namespace != "default" {
		t.Fatalf("got %+v", jobs)
	}
}

func TestParseCronJobs_IgnoresOtherKinds(t *testing.T) {
	data := []byte(`
apiVersion: v1
kind: Pod
metadata:
  name: irrelevant
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: also-irrelevant
`)
	jobs, err := ParseCronJobs(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 0 {
		t.Fatalf("got %d jobs, want 0", len(jobs))
	}
}

func TestParseCronJobs_IgnoresUnsupportedAPIVersion(t *testing.T) {
	data := []byte(`
apiVersion: batch/v2alpha1
kind: CronJob
metadata:
  name: future
spec:
  schedule: "* * * * *"
`)
	jobs, err := ParseCronJobs(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 0 {
		t.Fatalf("got %d jobs, want 0 (unsupported apiVersion)", len(jobs))
	}
}

func TestParseCronJobs_SupportsBatchV1Beta1(t *testing.T) {
	data := []byte(`
apiVersion: batch/v1beta1
kind: CronJob
metadata:
  name: legacy
spec:
  schedule: "0 3 * * *"
`)
	jobs, err := ParseCronJobs(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 1 || jobs[0].APIVersion != "batch/v1beta1" {
		t.Fatalf("got %+v", jobs)
	}
}

func TestParseCronJobs_MultipleDocuments(t *testing.T) {
	data := []byte(`
apiVersion: batch/v1
kind: CronJob
metadata:
  name: a
spec:
  schedule: "0 0 * * *"
---
apiVersion: batch/v1
kind: CronJob
metadata:
  name: b
spec:
  schedule: "0 1 * * *"
`)
	jobs, err := ParseCronJobs(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("got %d jobs, want 2", len(jobs))
	}
}

func TestParseCronJobs_InvalidYAML(t *testing.T) {
	data := []byte("kind: [this is not valid: yaml")
	if _, err := ParseCronJobs(data); err == nil {
		t.Error("expected error for invalid YAML, got nil")
	}
}
