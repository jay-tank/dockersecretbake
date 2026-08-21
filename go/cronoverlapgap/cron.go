package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// cronField is the parsed set of valid values for one of the five standard
// cron fields, plus whether the raw text was "*" (needed for the
// day-of-month / day-of-week OR-vs-AND rule described below).
type cronField struct {
	values map[int]bool
	isStar bool
}

func (f cronField) has(v int) bool { return f.values[v] }

// parseField parses a single standard cron field (minute, hour, day-of-month,
// month, or day-of-week) into the set of values it matches. It supports:
//   - "*"                 every value in [min,max]
//   - "*/n"                every nth value in [min,max]
//   - "a"                  a single value
//   - "a-b"                an inclusive range (wrapping if a > b, e.g. 22-2
//     for hours means 22,23,0,1,2 — used for overnight
//     windows)
//   - "a-b/n"              a stepped range (wrap-aware, same as above)
//   - comma-separated lists of any of the above, e.g. "1,15,*/10,22-2"
func parseField(field string, min, max int) (cronField, error) {
	result := cronField{values: map[int]bool{}}
	parts := strings.Split(field, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return cronField{}, fmt.Errorf("empty cron field element in %q", field)
		}

		step := 1
		base := part
		if idx := strings.Index(part, "/"); idx >= 0 {
			base = part[:idx]
			stepStr := part[idx+1:]
			s, err := strconv.Atoi(stepStr)
			if err != nil || s <= 0 {
				return cronField{}, fmt.Errorf("invalid step %q in cron field %q", stepStr, field)
			}
			step = s
		}

		var lo, hi int
		switch {
		case base == "*":
			result.isStar = true
			lo, hi = min, max
		case strings.Contains(base, "-"):
			bounds := strings.SplitN(base, "-", 2)
			a, err1 := strconv.Atoi(strings.TrimSpace(bounds[0]))
			b, err2 := strconv.Atoi(strings.TrimSpace(bounds[1]))
			if err1 != nil || err2 != nil {
				return cronField{}, fmt.Errorf("invalid range %q in cron field %q", base, field)
			}
			lo, hi = a, b
		default:
			v, err := strconv.Atoi(base)
			if err != nil {
				return cronField{}, fmt.Errorf("invalid value %q in cron field %q", base, field)
			}
			lo, hi = v, v
		}

		if lo < min || lo > max || hi < min || hi > max {
			return cronField{}, fmt.Errorf("value out of range [%d,%d] in cron field %q", min, max, field)
		}

		if lo <= hi {
			for v := lo; v <= hi; v += step {
				result.values[v] = true
			}
		} else {
			// Wraparound range, e.g. hours "22-2" or dow "5-1".
			span := (max - lo) + (hi - min) + 2
			v := lo
			for i := 0; i < span; i += step {
				result.values[v] = true
				v++
				if v > max {
					v = min
				}
			}
		}
	}
	return result, nil
}

// schedule is a fully parsed standard 5-field cron expression.
type schedule struct {
	minute cronField
	hour   cronField
	dom    cronField
	month  cronField
	dow    cronField
}

// macros are the trivial, non-ambiguous cron descriptors that translate
// directly onto the standard 5-field grammar. "@every" is deliberately NOT
// supported: it isn't part of standard cron syntax, has no fixed calendar
// meaning, and is not documented as supported by the Kubernetes CronJob
// schedule field.
var macros = map[string]string{
	"@yearly":   "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
	"@monthly":  "0 0 1 * *",
	"@weekly":   "0 0 * * 0",
	"@daily":    "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@hourly":   "0 * * * *",
}

// parseSchedule parses a standard 5-field cron expression (or one of the
// macros in the `macros` table) into a schedule.
func parseSchedule(expr string) (*schedule, error) {
	expr = strings.TrimSpace(expr)
	if m, ok := macros[expr]; ok {
		expr = m
	}

	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return nil, fmt.Errorf("expected 5 cron fields (or a supported @macro), got %q", expr)
	}

	minute, err := parseField(fields[0], 0, 59)
	if err != nil {
		return nil, err
	}
	hour, err := parseField(fields[1], 0, 23)
	if err != nil {
		return nil, err
	}
	dom, err := parseField(fields[2], 1, 31)
	if err != nil {
		return nil, err
	}
	month, err := parseField(fields[3], 1, 12)
	if err != nil {
		return nil, err
	}
	dow, err := parseField(fields[4], 0, 7)
	if err != nil {
		return nil, err
	}
	// Normalize day-of-week 7 (Sunday, ISO/cron alias) onto 0.
	if dow.has(7) {
		dow.values[0] = true
		delete(dow.values, 7)
	}

	return &schedule{minute: minute, hour: hour, dom: dom, month: month, dow: dow}, nil
}

// matches reports whether t is a fire time for the schedule. Follows
// standard POSIX cron day-matching semantics: if both day-of-month and
// day-of-week are restricted (neither is "*"), a day matches if EITHER
// field matches (OR), not both (AND). If only one is restricted, only that
// one is checked.
func (s *schedule) matches(t time.Time) bool {
	if !s.minute.has(t.Minute()) || !s.hour.has(t.Hour()) || !s.month.has(int(t.Month())) {
		return false
	}

	domMatch := s.dom.has(t.Day())
	dowMatch := s.dow.has(int(t.Weekday()))

	switch {
	case s.dom.isStar && s.dow.isStar:
		return true
	case s.dom.isStar:
		return dowMatch
	case s.dow.isStar:
		return domMatch
	default:
		return domMatch || dowMatch
	}
}

// simulationWindow is how far forward MinInterval scans to find the
// smallest gap between two consecutive fire times. Two years at one-minute
// resolution is enough to observe every combination of minute/hour/day-of-
// month/month/day-of-week that recurs at least twice a year, which covers
// every schedule dangerous enough for CO001 (by definition, a "short
// interval" schedule fires far more often than twice a year). Schedules
// whose true minimum gap is longer than the window (e.g. a specific
// weekday-of-a-specific-date combination that only recurs every few years)
// are reported using the smallest gap observed inside the window instead of
// their true multi-year minimum; this never causes a false CO001, since
// such schedules are, by construction, not short-interval schedules.
const simulationWindow = 2 * 366 * 24 * time.Hour

// simulationStart is a fixed Monday so the day-of-week cycle starts
// deterministically aligned with the day-of-month/month cycle.
var simulationStart = time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)

// MinInterval computes the minimum gap between two consecutive fire times
// of a standard 5-field cron expression (or supported @macro), by
// simulating the schedule minute-by-minute over simulationWindow. It
// returns an error if expr cannot be parsed.
func MinInterval(expr string) (time.Duration, error) {
	s, err := parseSchedule(expr)
	if err != nil {
		return 0, err
	}

	var last time.Time
	var haveLast bool
	min := time.Duration(-1)

	end := simulationStart.Add(simulationWindow)
	for t := simulationStart; t.Before(end); t = t.Add(time.Minute) {
		if !s.matches(t) {
			continue
		}
		if haveLast {
			gap := t.Sub(last)
			if min < 0 || gap < min {
				min = gap
			}
		}
		last = t
		haveLast = true
	}

	if !haveLast {
		return 0, fmt.Errorf("schedule %q never fires within the simulation window", expr)
	}
	if min < 0 {
		// Fired exactly once in the window: treat as "longer than the
		// window", which is far above any short-interval threshold.
		return simulationWindow, nil
	}
	return min, nil
}
