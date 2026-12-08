package settings

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseNpData(t *testing.T) {
	tests := []struct {
		body             string
		friends, blocked []string
		valid            bool
	}{
		{
			"<npdata><friends><npHandle>alice</npHandle><npHandle>bob</npHandle></friends><blocked><npHandle>mallory</npHandle></blocked></npdata>",
			[]string{"alice", "bob"}, []string{"mallory"}, true,
		},
		{"<npdata><friends><npHandle>alice</npHandle></friends></npdata>", []string{"alice"}, []string{}, true},
		{"<npdata></npdata>", []string{}, []string{}, true},
		{
			"<npdata><friends><npHandle> alice </npHandle><npHandle></npHandle><npHandle>alice</npHandle></friends></npdata>",
			[]string{"alice"}, []string{}, true,
		},
		{
			"<npdata><friends><npHandle>" + strings.Repeat("a", maxNpNameLength+1) + "</npHandle></friends></npdata>",
			[]string{}, []string{}, true,
		},
		{"not xml", nil, nil, false},
		{"", nil, nil, false},
	}
	for _, test := range tests {
		friends, blocked, err := parseNpData(strings.NewReader(test.body))
		if (err == nil) != test.valid {
			t.Errorf("%q: error %v, want valid %v", test.body, err, test.valid)
			continue
		}
		if test.valid && (!reflect.DeepEqual(friends, test.friends) || !reflect.DeepEqual(blocked, test.blocked)) {
			t.Errorf("%q: got %q/%q, want %q/%q", test.body, friends, blocked, test.friends, test.blocked)
		}
	}
}

func TestParseNpDataCapsNames(t *testing.T) {
	var b strings.Builder
	b.WriteString("<npdata><friends>")
	for i := 0; i < maxNpRelations+10; i++ {
		fmt.Fprintf(&b, "<npHandle>p%d</npHandle>", i)
	}
	b.WriteString("</friends></npdata>")
	friends, _, err := parseNpData(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(friends) != maxNpRelations {
		t.Errorf("got %d friends, want %d", len(friends), maxNpRelations)
	}
}
