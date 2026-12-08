package slot_filter

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestPlayerListFilters(t *testing.T) {
	owner := uuid.New()
	tests := []struct {
		filter                         PlayerListFilter
		table, ownerColumn, timeColumn string
	}{
		{NewHeartedSlotsFilter(owner), "hearts", "owner", "heart_time"},
		{NewQueuedSlotsFilter(owner), "queued_slots", "user_id", "added_at"},
	}
	for _, test := range tests {
		if want := "s.id IN (SELECT slot_id FROM " + test.table + " WHERE " + test.ownerColumn + " = $4)"; test.filter.whereConditions[0] != want {
			t.Errorf("%s: condition %s", test.table, test.filter.whereConditions[0])
		}
		if len(test.filter.extraParams) != 1 || test.filter.extraParams[0] != owner {
			t.Errorf("%s: params %v", test.table, test.filter.extraParams)
		}
		if want := "ORDER BY (SELECT MAX(m." + test.timeColumn + ") FROM " + test.table; !strings.Contains(test.filter.GetQueryBase(), want) {
			t.Errorf("%s: query %s", test.table, test.filter.GetQueryBase())
		}
		if !strings.Contains(countQuery("WHERE (domain = $1) AND (published) AND ("+test.filter.whereConditions[0]+")"), "= $2)") {
			t.Errorf("%s: the count query's owner isn't $2", test.table)
		}
	}
}
