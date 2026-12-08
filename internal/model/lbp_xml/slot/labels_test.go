package slot

import (
	"reflect"
	"testing"
)

func TestParseLabels(t *testing.T) {
	for in, want := range map[string][]string{
		"LABEL_Long,LABEL_Musical,LABEL_SinglePlayer": {"LABEL_Long", "LABEL_Musical", "LABEL_SinglePlayer"},
		"":                                 {},
		"LABEL_Long, LABEL_Long,,TAG_Boss": {"LABEL_Long"},
		"LABEL_,LABEL_a<b>,nope":           {},
		"LABEL_1,LABEL_2,LABEL_3,LABEL_4,LABEL_5,LABEL_6,LABEL_7,LABEL_8,LABEL_9,LABEL_10,LABEL_11": {
			"LABEL_1", "LABEL_2", "LABEL_3", "LABEL_4", "LABEL_5", "LABEL_6", "LABEL_7", "LABEL_8", "LABEL_9", "LABEL_10"},
	} {
		if got := ParseLabels(in); !reflect.DeepEqual(got, want) {
			t.Errorf("ParseLabels(%q) = %q, want %q", in, got, want)
		}
	}
}
