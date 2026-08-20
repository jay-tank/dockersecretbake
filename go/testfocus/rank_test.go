package main

import "testing"

func TestScore(t *testing.T) {
	cases := []struct {
		name     string
		coverage float64
		churn    int
		want     float64
	}{
		{"zero coverage high churn", 0, 20, 2000},
		{"full coverage any churn", 100, 50, 0},
		{"zero churn any coverage", 30, 0, 0},
		{"half coverage some churn", 50, 10, 500},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Score(c.coverage, c.churn)
			if got != c.want {
				t.Fatalf("Score(%v, %v) = %v, want %v", c.coverage, c.churn, got, c.want)
			}
		})
	}
}

func TestRankFiles_OrderedDescending(t *testing.T) {
	coverage := map[string]FileCoverage{
		"a.go": {Statements: 10, CoveredStatements: 0},  // 0%
		"b.go": {Statements: 10, CoveredStatements: 10}, // 100%
		"c.go": {Statements: 10, CoveredStatements: 5},  // 50%
	}
	churn := map[string]int{
		"a.go": 5,
		"b.go": 100,
		"c.go": 5,
	}

	ranked := RankFiles(coverage, churn)
	if len(ranked) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(ranked))
	}

	// a.go: 5 * 100 = 500; b.go: 100 * 0 = 0; c.go: 5 * 50 = 250
	if ranked[0].File != "a.go" {
		t.Fatalf("expected a.go first, got %s", ranked[0].File)
	}
	if ranked[1].File != "c.go" {
		t.Fatalf("expected c.go second, got %s", ranked[1].File)
	}
	if ranked[2].File != "b.go" {
		t.Fatalf("expected b.go third, got %s", ranked[2].File)
	}

	for i := 1; i < len(ranked); i++ {
		if ranked[i].Score > ranked[i-1].Score {
			t.Fatalf("not sorted descending at index %d", i)
		}
	}
}

func TestRankFiles_MissingChurnDefaultsZero(t *testing.T) {
	coverage := map[string]FileCoverage{
		"a.go": {Statements: 10, CoveredStatements: 0},
	}
	ranked := RankFiles(coverage, map[string]int{})
	if len(ranked) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(ranked))
	}
	if ranked[0].Score != 0 {
		t.Fatalf("expected score 0 for missing churn, got %v", ranked[0].Score)
	}
}

func TestRankFiles_MissingCoverageDefaultsZeroPercent(t *testing.T) {
	churn := map[string]int{"untracked.go": 3}
	ranked := RankFiles(map[string]FileCoverage{}, churn)
	if len(ranked) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(ranked))
	}
	if ranked[0].Coverage != 0 {
		t.Fatalf("expected 0 coverage, got %v", ranked[0].Coverage)
	}
	if ranked[0].Score != 300 {
		t.Fatalf("expected score 300, got %v", ranked[0].Score)
	}
}

func TestRankFiles_TieBrokenByFilename(t *testing.T) {
	coverage := map[string]FileCoverage{
		"z.go": {Statements: 10, CoveredStatements: 0},
		"a.go": {Statements: 10, CoveredStatements: 0},
	}
	churn := map[string]int{"z.go": 5, "a.go": 5}
	ranked := RankFiles(coverage, churn)
	if ranked[0].File != "a.go" || ranked[1].File != "z.go" {
		t.Fatalf("expected tie broken alphabetically, got %s, %s", ranked[0].File, ranked[1].File)
	}
}
