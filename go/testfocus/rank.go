package main

import "sort"

// RankedFile is one entry in the "what to test next" worklist.
type RankedFile struct {
	File     string  `json:"file"`
	Coverage float64 `json:"coveragePercent"`
	Churn    int     `json:"churn"`
	Score    float64 `json:"score"`
}

// Score combines coverage percentage and commit-churn count into a single
// priority value: higher is more urgent to test.
//
// score = churn * (100 - coveragePercent)
//
// A file with 0% coverage and high churn scores highest. A file with 100%
// coverage always scores 0 regardless of churn, since there's nothing left
// to gain from adding tests. A file with zero churn scores 0 regardless of
// coverage, since untouched code carries no regression risk signal here.
func Score(coveragePercent float64, churn int) float64 {
	gap := 100 - coveragePercent
	if gap < 0 {
		gap = 0
	}
	return float64(churn) * gap
}

// RankFiles combines per-file coverage and churn data into a worklist
// sorted by descending priority score. Files present in coverage but
// missing from churn are treated as having zero churn, and vice versa.
func RankFiles(coverage map[string]FileCoverage, churn map[string]int) []RankedFile {
	files := make(map[string]struct{}, len(coverage)+len(churn))
	for f := range coverage {
		files[f] = struct{}{}
	}
	for f := range churn {
		files[f] = struct{}{}
	}

	ranked := make([]RankedFile, 0, len(files))
	for f := range files {
		cov := coverage[f].Percent()
		ch := churn[f]
		ranked = append(ranked, RankedFile{
			File:     f,
			Coverage: cov,
			Churn:    ch,
			Score:    Score(cov, ch),
		})
	}

	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Score != ranked[j].Score {
			return ranked[i].Score > ranked[j].Score
		}
		return ranked[i].File < ranked[j].File
	})

	return ranked
}
