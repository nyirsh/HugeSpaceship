package query_builder

import (
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	"github.com/jackc/pgx/v5"
)

type SearchFilter interface {
	// RunQuery lists a page of levels. With labels, only levels with any of them: a game's label
	// filter. domain -1 is every domain, for the website, which has no label filter.
	RunQuery(tx pgx.Tx, domain int, skip, take uint, labels []string) (slot.PaginatedSlotList[slot.SearchSlot], error)
	GetQueryBase() string
}
