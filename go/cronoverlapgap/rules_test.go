package main

import "testing"

func deadline(s int64) *int64 { return &s }

func TestCheckCronJob_Forbid_AlwaysClean(t *testing.T) {
	cj := CronJob{Name: "x", Namespace: "ns", Schedule: "* * * * *", ConcurrencyPolicy: "Forbid"}
	if got := checkCronJob(cj); got != nil {
		t.Errorf("got %+v, want no findings", got)
	}
}

func TestCheckCronJob_Replace_AlwaysClean(t *testing.T) {
	cj := CronJob{Name: "x", Namespace: "ns", Schedule: "* * * * *", ConcurrencyPolicy: "Replace"}
	if got := checkCronJob(cj); got != nil {
		t.Errorf("got %+v, want no findings", got)
	}
}

func TestCheckCronJob_CO001_ShortIntervalNoDeadline(t *testing.T) {
	cj := CronJob{Name: "x", Namespace: "ns", Schedule: "*/5 * * * *"}
	findings := checkCronJob(cj)
	if len(findings) != 1 || findings[0].Code != "CO001" || findings[0].Severity != Blocker {
		t.Fatalf("got %+v", findings)
	}
}

func TestCheckCronJob_CO001_ExplicitAllowShortIntervalNoDeadline(t *testing.T) {
	cj := CronJob{Name: "x", Namespace: "ns", Schedule: "* * * * *", ConcurrencyPolicy: "Allow"}
	findings := checkCronJob(cj)
	if len(findings) != 1 || findings[0].Code != "CO001" {
		t.Fatalf("got %+v", findings)
	}
}

func TestCheckCronJob_NoCO001WhenDeadlineSet(t *testing.T) {
	cj := CronJob{Name: "x", Namespace: "ns", Schedule: "*/5 * * * *", ActiveDeadlineSeconds: deadline(120)}
	findings := checkCronJob(cj)
	if len(findings) != 1 || findings[0].Code != "CO002" {
		t.Fatalf("got %+v, want CO002 (deadline present downgrades from CO001)", findings)
	}
}

func TestCheckCronJob_NoCO001WhenDeadlineZero(t *testing.T) {
	// activeDeadlineSeconds: 0 is not a meaningful bound in practice; treat
	// as absent for the purposes of this heuristic (matches the <= 0 guard).
	cj := CronJob{Name: "x", Namespace: "ns", Schedule: "*/5 * * * *", ActiveDeadlineSeconds: deadline(0)}
	findings := checkCronJob(cj)
	if len(findings) != 1 || findings[0].Code != "CO001" {
		t.Fatalf("got %+v, want CO001 (zero deadline treated as absent)", findings)
	}
}

func TestCheckCronJob_CO002_LongIntervalNoPolicy(t *testing.T) {
	cj := CronJob{Name: "x", Namespace: "ns", Schedule: "0 3 * * *"}
	findings := checkCronJob(cj)
	if len(findings) != 1 || findings[0].Code != "CO002" || findings[0].Severity != Warning {
		t.Fatalf("got %+v", findings)
	}
}

func TestCheckCronJob_UnparseableSchedule(t *testing.T) {
	cj := CronJob{Name: "x", Namespace: "ns", Schedule: "not a schedule"}
	findings := checkCronJob(cj)
	if len(findings) != 1 || findings[0].Code != "CO000" {
		t.Fatalf("got %+v", findings)
	}
}

func TestCheckCronJobs_SortedAndAggregated(t *testing.T) {
	jobs := []CronJob{
		{Name: "b", Namespace: "z", Schedule: "0 3 * * *"},
		{Name: "a", Namespace: "a", Schedule: "* * * * *"},
		{Name: "clean", Namespace: "a", Schedule: "* * * * *", ConcurrencyPolicy: "Forbid"},
	}
	findings := CheckCronJobs(jobs)
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
	}
	if findings[0].Namespace != "a" || findings[1].Namespace != "z" {
		t.Errorf("findings not sorted by namespace: %+v", findings)
	}
}
