package slot_filter

// BusiestFilter lists the given levels in the order given: the levels players are in, most players
// first
type BusiestFilter struct {
	*baseSlotFilter
}

func (f BusiestFilter) GetQueryBase() string {
	return slotSQL + " ORDER BY array_position($4::bigint[], s.id::bigint) OFFSET $2 LIMIT $3;"
}

func NewBusiestFilter(levelIDs []int64) BusiestFilter {
	filter := BusiestFilter{}
	filter.baseSlotFilter = newBaseSlotFilter(filter.GetQueryBase, []string{"s.id = ANY($4::bigint[])"}, levelIDs)
	return filter
}
