package lbp_xml

import (
	"net/http/httptest"
	"reflect"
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

func TestLabelFilters(t *testing.T) {
	for query, want := range map[string][]string{
		"":                        {},
		"labelFilter0=LABEL_Long": {"LABEL_Long"},
		"labelFilter0=LABEL_Long&labelFilter1=LABEL_Quick&labelFilter4=LABEL_Funny": {"LABEL_Long", "LABEL_Quick", "LABEL_Funny"},
		"labelFilter1=LABEL_Long&labelFilter5=LABEL_Quick&labelFilter2=TAG_Boss":    {"LABEL_Long"},
		"labelFilter0=LABEL_Long&labelFilter1=LABEL_Long":                           {"LABEL_Long"},
	} {
		r := httptest.NewRequest("GET", "/slots/lolcatftw/a?pageStart=1&pageSize=10&"+query, nil)
		if got := LabelFilters(r); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %q, want %q", query, got, want)
		}
	}
}
