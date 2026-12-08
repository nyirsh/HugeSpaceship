package slot_filter

import (
	"reflect"
	"strings"
	"testing"
)

func TestLabelFilters(t *testing.T) {
	label := NewLabelFilter("LABEL_Long")
	if !reflect.DeepEqual(label.extraParams, []any{"LABEL_Long"}) || !strings.HasSuffix(label.GetQueryBase(), "ORDER BY s.id DESC OFFSET $2 LIMIT $3;") {
		t.Errorf("label filter: %v, %s", label.extraParams, label.GetQueryBase())
	}

	like := NewLikeFilter(7)
	if !reflect.DeepEqual(like.extraParams, []any{int64(7)}) || len(like.whereConditions) != 2 {
		t.Errorf("like filter: %v, %v", like.extraParams, like.whereConditions)
	}
	// The count has no page: the level moves from $4 to $2
	where := "WHERE (domain = $1) AND (published) AND (" + strings.Join(like.whereConditions, ") AND (") + ")"
	if got := countQuery(where); strings.Contains(got, "$4") || !strings.Contains(got, "s.id <> $2::bigint") {
		t.Errorf("count query: %s", got)
	}
}
