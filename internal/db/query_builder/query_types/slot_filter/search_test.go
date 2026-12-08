package slot_filter

import "testing"

func TestLikePattern(t *testing.T) {
	tests := map[string]string{
		"Fff":   "%Fff%",
		"100%":  `%100\%%`,
		"a_b":   `%a\_b%`,
		`back\`: `%back\\%`,
		"":      "%%",
	}
	for text, want := range tests {
		if got := likePattern(text); got != want {
			t.Errorf("likePattern(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestCountQuery(t *testing.T) {
	tests := map[string]string{
		"WHERE (domain = $1) AND (published)":                                   "SELECT COUNT(1) FROM slots AS s WHERE (domain = $1) AND (published)",
		"WHERE (domain = $1) AND (published) AND (s.uploader = $4)":             "SELECT COUNT(1) FROM slots AS s WHERE (domain = $1) AND (published) AND (s.uploader = $2)",
		"WHERE (domain = $1) AND (published) AND (s.name ILIKE $4 OR s.x = $5)": "SELECT COUNT(1) FROM slots AS s WHERE (domain = $1) AND (published) AND (s.name ILIKE $2 OR s.x = $3)",
		"WHERE (domain = $1) AND (published) AND (s.a = $14)":                   "SELECT COUNT(1) FROM slots AS s WHERE (domain = $1) AND (published) AND (s.a = $12)",
	}
	for where, want := range tests {
		if got := countQuery(where); got != want {
			t.Errorf("countQuery(%q) =\n%q, want\n%q", where, got, want)
		}
	}
}
