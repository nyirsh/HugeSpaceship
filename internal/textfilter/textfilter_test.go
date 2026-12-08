package textfilter

import "testing"

func TestFilter(t *testing.T) {
	f := New([]string{"bad", " Worse ", "", "  ", "Ärger", "two words", "very bad thing", "no-good"})
	tests := []struct{ in, want string }{
		{"", ""},
		{"nothing to see", "nothing to see"},
		{"bad", "***"},
		{"This is BAD, really Bad!", "This is ***, really ***!"},
		{"badge abad bad2", "badge abad bad2"},
		{"bad bad\nworse", "*** ***\n*****"},
		{"so much ärger", "so much *****"},
		{"<b>bad</b>", "<b>***</b>"},

		// Phrases
		{"two words", "*** *****"},
		{"Two  WORDS here", "***  ***** here"},
		{"two-words, two\nwords", "***-*****, ***\n*****"},
		{"two other words", "two other words"},
		{"two", "two"},
		{"words two", "words two"},
		{"two two words", "two *** *****"},
		{"a very bad thing", "a **** *** *****"},
		{"a very bad idea", "a very *** idea"}, // "bad" is filtered on its own
		{"no good, nogood", "** ****, nogood"}, // punctuation in an entry separates its words
	}
	for _, test := range tests {
		if got := f.Filter(test.in); got != test.want {
			t.Errorf("Filter(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

func TestFilterLeavesUnmatchedTextAlone(t *testing.T) {
	invalid := "fine \xff text"
	if got := New([]string{"bad"}).Filter(invalid); got != invalid {
		t.Errorf("got %q, want the text unchanged", got)
	}
}

func TestEmptyFilter(t *testing.T) {
	for _, f := range []*Filter{nil, {}, New(nil), New([]string{"", " - "})} {
		if got := f.Filter("bad words"); got != "bad words" {
			t.Errorf("got %q, want the text unchanged", got)
		}
	}
}
