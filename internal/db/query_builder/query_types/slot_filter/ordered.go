package slot_filter

// OrderedFilter lists every published level, sorted by one of the counts slot.sql makes, highest
// first, and newest first among equals
type OrderedFilter struct {
	*baseSlotFilter
	column string
}

func (f OrderedFilter) GetQueryBase() string {
	return slotSQL + " ORDER BY " + f.column + " DESC, s.id DESC OFFSET $2 LIMIT $3;"
}

func newOrderedFilter(column string) OrderedFilter {
	filter := OrderedFilter{column: column}
	filter.baseSlotFilter = newBaseSlotFilter(filter.GetQueryBase, nil)
	return filter
}

// NewMostHeartedFilter lists the levels with the most hearts first
func NewMostHeartedFilter() OrderedFilter {
	return newOrderedFilter("heart_count")
}

// NewMostUniquePlaysFilter lists the levels the most players have played first
func NewMostUniquePlaysFilter() OrderedFilter {
	return newOrderedFilter("play_count")
}
