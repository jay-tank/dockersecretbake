package main

import "sort"

// Severity classifies a Finding's confidence/urgency.
type Severity string

const (
	SeverityBlocker Severity = "blocker" // EV001
	SeverityWarning Severity = "warning" // EV002
)

// Finding is one flagged near-miss pair of distinct env var names.
type Finding struct {
	Code     string       `json:"code"`
	Severity Severity     `json:"severity"`
	NameA    string       `json:"name_a"`
	NameB    string       `json:"name_b"`
	Distance int          `json:"distance"`
	OccursA  []Occurrence `json:"occurrences_a"`
	OccursB  []Occurrence `json:"occurrences_b"`
	Message  string       `json:"message"`
}

// exclusionPairs is a short, hard-coded list of name pairs that are common,
// clearly-intentional variants rather than typos, even though their edit
// distance is small. This list is deliberately short — see DETAILS.md for
// why envvartypogap does NOT try to suppress every plausible-looking
// same-prefix variant (e.g. API_KEY vs API_KEYS is intentionally NOT
// excluded: a plural/singular slip on a security-relevant name is exactly
// the kind of thing worth a human glance).
var exclusionPairs = map[[2]string]bool{
	{"HTTP_PROXY", "HTTPS_PROXY"}: true,
	{"HTTPS_PROXY", "HTTP_PROXY"}: true,
	{"NO_PROXY", "no_proxy"}:      true,
	{"http_proxy", "https_proxy"}: true,
	{"https_proxy", "http_proxy"}: true,
}

func isExcluded(a, b string) bool {
	return exclusionPairs[[2]string{a, b}] || exclusionPairs[[2]string{b, a}]
}

// Analyze groups occurrences by env var name, then compares every distinct
// pair of names and produces a Finding for any near-miss pair (Levenshtein
// distance 1 or 2) not on the exclusion list.
func Analyze(occs []Occurrence) []Finding {
	byName := map[string][]Occurrence{}
	var names []string
	for _, o := range occs {
		if _, ok := byName[o.Name]; !ok {
			names = append(names, o.Name)
		}
		byName[o.Name] = append(byName[o.Name], o)
	}
	sort.Strings(names)

	var findings []Finding
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			a, b := names[i], names[j]
			if isExcluded(a, b) {
				continue
			}
			dist := Levenshtein(a, b)
			if dist < 1 || dist > 2 {
				continue
			}

			occA := byName[a]
			occB := byName[b]
			singleA := len(occA) == 1
			singleB := len(occB) == 1

			var f Finding
			f.NameA, f.NameB, f.Distance = a, b, dist
			f.OccursA, f.OccursB = occA, occB

			if singleA || singleB {
				f.Code = "EV001"
				f.Severity = SeverityBlocker
				f.Message = "near-miss env var names where one is used in only a single location — likely a typo of the other"
			} else {
				f.Code = "EV002"
				f.Severity = SeverityWarning
				f.Message = "near-miss env var names, both used in multiple locations — could be a typo, could be two legitimately different variables"
			}
			findings = append(findings, f)
		}
	}

	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Code != findings[j].Code {
			return findings[i].Code < findings[j].Code
		}
		if findings[i].NameA != findings[j].NameA {
			return findings[i].NameA < findings[j].NameA
		}
		return findings[i].NameB < findings[j].NameB
	})

	return findings
}
