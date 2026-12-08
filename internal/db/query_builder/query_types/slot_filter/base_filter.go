package slot_filter

import (
	"context"
	_ "embed"
	"fmt"
	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/common"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	"github.com/jackc/pgx/v5"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type baseSlotFilter struct {
	extraParams     []any
	whereConditions []string
	queryFunc       func() string
}

//go:embed slot.sql
var slotSQL string

func (b baseSlotFilter) GetQueryBase() string {
	return slotSQL
}

func (b baseSlotFilter) RunQuery(tx pgx.Tx, domain int, skip, take uint, labels []string) (slot.PaginatedSlotList[slot.SearchSlot], error) {
	slots := slot.PaginatedSlotList[slot.SearchSlot]{}

	params := []any{
		skip - 1, take,
	}
	if domain >= 0 {
		params = append([]any{domain}, params...)
	}

	var whereString string
	domainParam := false
	if domain >= 0 {
		whereString = "WHERE (domain = $1) AND (published)"
		domainParam = true
	}
	if b.whereConditions != nil {
		for _, where := range b.whereConditions {
			whereString += fmt.Sprintf(" AND (%s)", where)
		}
	}
	extraParams := b.extraParams
	// The game's label filter, after the filter's own parameters, as Refresh's: levels with any of
	// the labels
	if len(labels) > 0 && domainParam {
		extraParams = append(append([]any{}, extraParams...), labels)
		whereString += fmt.Sprintf(" AND (s.author_labels && $%d::text[])", 3+len(extraParams))
	}

	query := fmt.Sprintf(b.queryFunc(), whereString)
	placeHolderCount := strings.Count(query, "?")
	for i := 1; i < placeHolderCount+1; i++ {
		if domainParam {
			query = strings.Replace(query, "?", "$"+strconv.Itoa(i+1), 1)
		} else {
			query = strings.Replace(query, "?", "$"+strconv.Itoa(i), 1)
		}
	}

	params = append(params, extraParams...)

	rows, err := tx.Query(context.Background(), query, params...)
	s, err := pgx.CollectRows[slot.SearchSlot](rows, pgx.RowToStructByNameLax[slot.SearchSlot])
	slots.Slots = s

	if err != nil {
		return slot.PaginatedSlotList[slot.SearchSlot]{}, err
	}

	for i, s := range slots.Slots {
		if s.Name == "" {
			slots.Slots[i].Name = "Untitled Level"
		}
		slots.Slots[i].NPHandle, err = db.NpHandleByUserIDTx(tx, s.Uploader)
		slots.Slots[i].Type = "user"
		slots.Slots[i].Location = common.Location{
			X: s.LocationX,
			Y: s.LocationY,
		}
		slots.Slots[i].AverageRating = 3
		slots.Slots[i].SearchScore = 10000
		slots.Slots[i].Icon = strings.TrimSpace(s.Icon)
		slots.Slots[i].Lbp2PlayCount = s.PlayCount
		slots.Slots[i].Lbp2CompletionCount = s.CompletionCount
		slots.Slots[i].CommentsEnabled = slot.LevelFeatures.Comments
		slots.Slots[i].ReviewsEnabled = slot.LevelFeatures.Reviews
		slots.Slots[i].Labels = s.AuthorLabels
	}

	// The total is of the levels the filter matches, not of all levels, or the game offers pages
	// that hold nothing
	if domain >= 0 {
		countParams := append([]any{domain}, extraParams...)
		err = tx.QueryRow(context.Background(), countQuery(whereString), countParams...).Scan(&slots.Total)
	} else {
		slots.Total, err = db.GetTotalSlots(tx)
	}
	slots.HintStart = uint64(math.Min(float64(skip+take), float64(slots.Total)))

	return slots, err
}

// A $ parameter in a filter's conditions: $1 is the domain, $2 and $3 the page's offset and size,
// and the filter's own parameters follow
var placeholder = regexp.MustCompile(`\$([0-9]+)`)

// countQuery counts the levels that whereString (domain, published and the filter's conditions)
// matches. It has no page, so the filter's own parameters move down two, from $4 to $2.
func countQuery(whereString string) string {
	where := placeholder.ReplaceAllStringFunc(whereString, func(p string) string {
		n, _ := strconv.Atoi(p[1:])
		if n >= 4 {
			n -= 2
		}
		return "$" + strconv.Itoa(n)
	})
	return "SELECT COUNT(1) FROM slots AS s " + where
}

func newBaseSlotFilter(sqlFunc func() string, whereConditions []string, extraParams ...any) *baseSlotFilter {
	return &baseSlotFilter{
		extraParams:     extraParams,
		whereConditions: whereConditions,
		queryFunc:       sqlFunc,
	}
}
