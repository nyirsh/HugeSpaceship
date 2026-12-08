package slot_filter

// TeamPicksFilter lists the levels an admin picked, the newest pick first, as Refresh lists them
type TeamPicksFilter struct {
	*baseSlotFilter
}

func (f TeamPicksFilter) GetQueryBase() string {
	return slotSQL + " ORDER BY s.team_picked_at DESC, s.id DESC OFFSET $2 LIMIT $3;"
}

func NewTeamPicksFilter() TeamPicksFilter {
	filter := TeamPicksFilter{}
	filter.baseSlotFilter = newBaseSlotFilter(filter.GetQueryBase, []string{"s.team_picked_at IS NOT NULL"})
	return filter
}
