package lbp_xml

import (
	"net/http/httptest"
	"testing"
)

func TestGetPage(t *testing.T) {
	tests := []struct {
		query       string
		start, size uint64
	}{
		{"pageStart=1&pageSize=10", 1, 10},
		{"pageStart=11&pageSize=5", 11, 5},
		{"", 1, 20},
		{"pageStart=0&pageSize=0", 1, 20},
		{"pageStart=x&pageSize=-3", 1, 20},
		{"pageStart=3&pageSize=1000", 3, 50},
	}
	for _, test := range tests {
		start, size := GetPage(httptest.NewRequest("GET", "/x?"+test.query, nil), 20, 50)
		if start != test.start || size != test.size {
			t.Errorf("%q: got %d, %d, want %d, %d", test.query, start, size, test.start, test.size)
		}
	}
}
