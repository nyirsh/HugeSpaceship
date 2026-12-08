package slot_filter

import (
	"strings"
	"testing"
)

func TestOrderedFilters(t *testing.T) {
	for filter, column := range map[OrderedFilter]string{
		NewMostHeartedFilter():     "heart_count",
		NewMostUniquePlaysFilter(): "play_count",
	} {
		if want := "ORDER BY " + column + " DESC, s.id DESC OFFSET $2 LIMIT $3;"; !strings.HasSuffix(filter.GetQueryBase(), want) {
			t.Errorf("%s: got %s", column, filter.GetQueryBase())
		}
	}
}
