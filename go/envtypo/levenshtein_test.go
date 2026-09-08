package main

import "testing"

func TestLevenshtein(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"", "abc", 3},
		{"abc", "", 3},
		{"JWT_SECRET", "JWT_SECRET", 0},
		{"JWT_SECRET", "JWT_SECERT", 2}, // transposition of R/E costs 2 under substitution-only distance
		{"API_KEY", "API_KEYS", 1},
		{"kitten", "sitting", 3},
		{"flaw", "lawn", 2},
		{"a", "b", 1},
		{"abc", "xyz", 3},
		{"DB_HOST", "DB_PORT", 2},
		{"HOST", "HOSTS", 1},
		{"", "a", 1},
		{"a", "", 1},
		{"gumbo", "gambol", 2},
		{"book", "back", 2},
	}

	for _, c := range cases {
		got := Levenshtein(c.a, c.b)
		if got != c.want {
			t.Errorf("Levenshtein(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLevenshteinSymmetric(t *testing.T) {
	pairs := [][2]string{
		{"JWT_SECRET", "JWT_SECERT"},
		{"API_KEY", "API_KEYS"},
		{"kitten", "sitting"},
		{"", "abc"},
	}
	for _, p := range pairs {
		if Levenshtein(p[0], p[1]) != Levenshtein(p[1], p[0]) {
			t.Errorf("Levenshtein not symmetric for %q, %q", p[0], p[1])
		}
	}
}
