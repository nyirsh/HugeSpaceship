package slots

import (
	"net/http/httptest"
	"testing"
)

func TestParseDPadRating(t *testing.T) {
	tests := []struct {
		query  string
		rating int
		ok     bool
	}{
		{"rating=1", 1, true},
		{"rating=-1", -1, true},
		{"rating=0", 0, true},
		{"rating=5", 1, true},
		{"rating=-3", -1, true},
		{"rating=x", 0, false},
		{"", 0, false},
	}
	for _, test := range tests {
		rating, ok := parseDPadRating(httptest.NewRequest("POST", "/dpadrate/user/1?"+test.query, nil))
		if rating != test.rating || ok != test.ok {
			t.Errorf("%q: got %d, %v, want %d, %v", test.query, rating, ok, test.rating, test.ok)
		}
	}
}
