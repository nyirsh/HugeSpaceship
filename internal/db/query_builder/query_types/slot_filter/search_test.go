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
