package slot_filter

import (
	"fmt"

	"github.com/google/uuid"
)

// PlayerListFilter lists the levels in one of a player's lists (hearted, queued), most recently
// added first
type PlayerListFilter struct {
	*baseSlotFilter
	order string
}

func (f PlayerListFilter) GetQueryBase() string {
	return slotSQL + f.order
}

// newPlayerListFilter lists the levels in table whose ownerColumn is owner, by timeColumn
func newPlayerListFilter(table, ownerColumn, timeColumn string, owner uuid.UUID) PlayerListFilter {
	filter := PlayerListFilter{order: fmt.Sprintf(
		" ORDER BY (SELECT MAX(m.%[3]s) FROM %[1]s AS m WHERE m.slot_id = s.id AND m.%[2]s = $4) DESC, s.id DESC OFFSET $2 LIMIT $3;",
		table, ownerColumn, timeColumn)}
	filter.baseSlotFilter = newBaseSlotFilter(filter.GetQueryBase,
		[]string{fmt.Sprintf("s.id IN (SELECT slot_id FROM %s WHERE %s = $4)", table, ownerColumn)}, owner)
	return filter
}

// NewHeartedSlotsFilter lists the levels a player has hearted
func NewHeartedSlotsFilter(owner uuid.UUID) PlayerListFilter {
	return newPlayerListFilter("hearts", "owner", "heart_time", owner)
}

// NewQueuedSlotsFilter lists the levels a player has queued to play later
func NewQueuedSlotsFilter(owner uuid.UUID) PlayerListFilter {
	return newPlayerListFilter("queued_slots", "user_id", "added_at", owner)
}
