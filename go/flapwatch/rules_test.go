package main

import "testing"

func TestParsePromDuration(t *testing.T) {
	cases := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{"0s", 0, false},
		{"0m", 0, false},
		{"5m", 5 * 60 * 1000, false},
		{"30s", 30 * 1000, false},
		{"1h", 60 * 60 * 1000, false},
		{"1h30m", 90 * 60 * 1000, false},
		{"1w2d3h4m5s6ms", (7+2)*24*60*60*1000 + 3*60*60*1000 + 4*60*1000 + 5*1000 + 6, false},
		{"1d", 24 * 60 * 60 * 1000, false},
		{"1y", 365 * 24 * 60 * 60 * 1000, false},
		{"100ms", 100, false},
		{"", 0, true},
		{"abc", 0, true},
		{"5", 0, true},
		{"5x", 0, true},
		{"m5", 0, true},
		{"-5m", 0, true},
	}

	for _, c := range cases {
		got, err := parsePromDuration(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("parsePromDuration(%q): expected error, got %d", c.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("parsePromDuration(%q): unexpected error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("parsePromDuration(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestLooksHighSeverity(t *testing.T) {
	cases := []struct {
		name string
		rule AlertRule
		want bool
	}{
		{
			name: "severity critical label",
			rule: AlertRule{Labels: map[string]string{"severity": "critical"}},
			want: true,
		},
		{
			name: "severity page label",
			rule: AlertRule{Labels: map[string]string{"severity": "page"}},
			want: true,
		},
		{
			name: "severity info label",
			rule: AlertRule{Labels: map[string]string{"severity": "info"}},
			want: false,
		},
		{
			name: "summary mentions page",
			rule: AlertRule{Annotations: map[string]string{"summary": "Please page on-call"}},
			want: true,
		},
		{
			name: "description mentions urgent",
			rule: AlertRule{Annotations: map[string]string{"description": "This is urgent, act now"}},
			want: true,
		},
		{
			name: "no signal at all",
			rule: AlertRule{Labels: map[string]string{"team": "infra"}, Annotations: map[string]string{"summary": "disk is fine-ish"}},
			want: false,
		},
	}

	for _, c := range cases {
		if got := looksHighSeverity(c.rule); got != c.want {
			t.Errorf("%s: looksHighSeverity() = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestCheckRules(t *testing.T) {
	files := []RuleFile{
		{
			Path: "rules.yml",
			Groups: []RuleGroup{
				{
					Name: "g1",
					Rules: []AlertRule{
						{Record: "job:x:rate5m", Expr: "sum(x)"}, // recording rule, always skipped
						{
							Alert:       "PagingNoFor",
							Expr:        "up == 0",
							Labels:      map[string]string{"severity": "critical"},
							Annotations: map[string]string{"summary": "target down"},
						}, // AD001
						{
							Alert:       "LowNoFor",
							Expr:        "node_load1 > 4",
							Labels:      map[string]string{"severity": "info"},
							Annotations: map[string]string{"summary": "load high"},
						}, // AD002
						{
							Alert:  "ZeroFor",
							Expr:   "up == 0",
							For:    "0s",
							Labels: map[string]string{"severity": "critical"},
						}, // AD001, zero duration
						{
							Alert:  "GoodAlert",
							Expr:   "up == 0",
							For:    "5m",
							Labels: map[string]string{"severity": "critical"},
						}, // clean
						{
							Alert: "BadForValue",
							Expr:  "up == 0",
							For:   "notaduration",
						}, // AD002, invalid duration string treated as missing/invalid
					},
				},
			},
		},
	}

	findings := CheckRules(files)
	if len(findings) != 4 {
		t.Fatalf("expected 4 findings, got %d: %+v", len(findings), findings)
	}

	byAlert := map[string]Finding{}
	for _, f := range findings {
		byAlert[f.AlertName] = f
	}

	if f, ok := byAlert["PagingNoFor"]; !ok || f.Code != "AD001" || f.Severity != Blocker {
		t.Errorf("PagingNoFor: expected AD001/blocker, got %+v (found=%v)", f, ok)
	}
	if f, ok := byAlert["LowNoFor"]; !ok || f.Code != "AD002" || f.Severity != Warning {
		t.Errorf("LowNoFor: expected AD002/warning, got %+v (found=%v)", f, ok)
	}
	if f, ok := byAlert["ZeroFor"]; !ok || f.Code != "AD001" || f.Severity != Blocker {
		t.Errorf("ZeroFor: expected AD001/blocker, got %+v (found=%v)", f, ok)
	}
	if _, ok := byAlert["GoodAlert"]; ok {
		t.Errorf("GoodAlert: expected no finding, but one was raised")
	}
	if f, ok := byAlert["BadForValue"]; !ok || f.Code != "AD002" {
		t.Errorf("BadForValue: expected AD002 (non-critical, invalid for:), got %+v (found=%v)", f, ok)
	}
}
