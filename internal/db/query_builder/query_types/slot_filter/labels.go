package slot_filter

// LabelFilter lists the levels whose creator gave them a label, newest first
type LabelFilter struct {
	*baseSlotFilter
}

func (f LabelFilter) GetQueryBase() string {
	return slotSQL + " ORDER BY s.id DESC OFFSET $2 LIMIT $3;"
}

func NewLabelFilter(label string) LabelFilter {
	filter := LabelFilter{}
	filter.baseSlotFilter = newBaseSlotFilter(filter.GetQueryBase, []string{"$4::text = ANY(s.author_labels)"}, label)
	return filter
}

// LikeFilter lists the levels that share labels with a level, the most shared first, then the
// newest
type LikeFilter struct {
	*baseSlotFilter
}

func (f LikeFilter) GetQueryBase() string {
	return slotSQL + ` ORDER BY cardinality(ARRAY(
		SELECT unnest(s.author_labels) INTERSECT SELECT unnest(l.author_labels) FROM slots AS l WHERE l.id = $4::bigint
	)) DESC, s.id DESC OFFSET $2 LIMIT $3;`
}

func NewLikeFilter(levelID uint64) LikeFilter {
	filter := LikeFilter{}
	filter.baseSlotFilter = newBaseSlotFilter(filter.GetQueryBase, []string{
		"s.id <> $4::bigint",
		"s.author_labels && (SELECT l.author_labels FROM slots AS l WHERE l.id = $4::bigint)",
	}, int64(levelID))
	return filter
}
