package slots

import (
	"encoding/xml"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	httpUtils "github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/jackc/pgx/v5"
)

// The most levels one slotList request looks up
const maxSlotsPerRequest = 100

// requestedSlotIDs is the s parameters of a slotList request that are level IDs (numbers above 0),
// without repeated ones, and no more than maxSlotsPerRequest of them
func requestedSlotIDs(r *http.Request) []uint64 {
	seen := map[uint64]bool{}
	var ids []uint64
	for _, s := range r.URL.Query()["s"] {
		id, err := strconv.ParseUint(s, 10, 64)
		if err != nil || id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
		if len(ids) == maxSlotsPerRequest {
			break
		}
	}
	return ids
}

// SlotListPage is slotList's answer: player levels and the game's own levels in the order asked
// for, each a <slot> with its type
type SlotListPage struct {
	XMLName   xml.Name `xml:"slots"`
	Total     int      `xml:"total,attr"`
	HintStart int      `xml:"hint_start,attr"`
	Slots     []any    `xml:"slot"`
}

// newSlotListPage is the levels found as the whole list: hint_start 0, as there's no next page
func newSlotListPage(slots []any) SlotListPage {
	return SlotListPage{Total: len(slots), Slots: slots}
}

// SlotListHandler answers slotList?s=1&s=2, the game's lookup of levels by ID, as Project
// Lighthouse does: a published player level with that ID, or else one of the game's own levels
// with it, which the server knows nothing about beyond the ID
func SlotListHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}

		slots := []any{}
		for _, id := range requestedSlotIDs(r) {
			s, err := db.GetSlot(conn, id)
			if errors.Is(err, pgx.ErrNoRows) {
				slots = append(slots, newDeveloperSlot(id))
				continue
			}
			if err != nil {
				slog.Error("Failed to get level", slog.Uint64("id", id), slog.Any("error", err))
				httpUtils.HttpLog(w, http.StatusInternalServerError, levelFetchError)
				return
			}
			slots = append(slots, s)
		}

		list := newSlotListPage(slots)
		if err := httpUtils.XMLMarshal(w, &list); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}
