package settings

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestParsePrivacySettings(t *testing.T) {
	tests := []struct {
		body            string
		levels, profile string
		valid           bool
	}{
		{"<privacySettings><levelVisibility>psn</levelVisibility><profileVisibility>game</profileVisibility></privacySettings>", "psn", "game", true},
		{"<privacySettings><profileVisibility>all</profileVisibility></privacySettings>", "", "all", true},
		{"<privacySettings><levelVisibility>friends</levelVisibility></privacySettings>", "", "", false},
		{"<privacySettings><profileVisibility>ALL</profileVisibility></privacySettings>", "", "", false},
		{"not xml", "", "", false},
		{"", "", "", false},
	}
	for _, test := range tests {
		p, err := parsePrivacySettings(strings.NewReader(test.body))
		if (err == nil) != test.valid {
			t.Errorf("%q: error %v, want valid %v", test.body, err, test.valid)
			continue
		}
		if test.valid && (p.LevelVisibility != test.levels || p.ProfileVisibility != test.profile) {
			t.Errorf("%q: got %q/%q, want %q/%q", test.body, p.LevelVisibility, p.ProfileVisibility, test.levels, test.profile)
		}
	}
}

func TestPrivacySettingsDefaults(t *testing.T) {
	p := PrivacySettings{ProfileVisibility: "psn"}.withDefaults()
	out, err := xml.Marshal(&p)
	if err != nil {
		t.Fatal(err)
	}
	want := "<privacySettings><levelVisibility>all</levelVisibility><profileVisibility>psn</profileVisibility></privacySettings>"
	if string(out) != want {
		t.Errorf("got %s, want %s", out, want)
	}
}
