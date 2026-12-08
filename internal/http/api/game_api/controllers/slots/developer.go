package slots

import (
	"encoding/xml"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	httpUtils "github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

// DeveloperSlot is one of the game's own levels (story levels and the like), which the game knows
// by its ID alone. The server keeps nothing about them yet, so their counts are all 0.
type DeveloperSlot struct {
	XMLName         xml.Name `xml:"slot"`
	Type            string   `xml:"type,attr"`
	ID              uint64   `xml:"id"`
	PlayerCount     uint64   `xml:"playerCount"`
	CommentCount    uint64   `xml:"commentCount"`
	PhotoCount      uint64   `xml:"photoCount"`
	ReviewCount     uint64   `xml:"reviewCount"`
	CommentsEnabled bool     `xml:"commentsEnabled"`
	ReviewsEnabled  bool     `xml:"reviewsEnabled"`
}

func newDeveloperSlot(id uint64) DeveloperSlot {
	return DeveloperSlot{Type: "developer", ID: id, CommentsEnabled: true, ReviewsEnabled: true}
}

// parseSlotID reads a level's ID from the path: a number above 0
func parseSlotID(r *http.Request) (uint64, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	return id, err == nil && id != 0
}

// GetDeveloperSlotHandler answers s/developer/{id}
func GetDeveloperSlotHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseSlotID(r)
		if !ok {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid level id")
			return
		}
		s := newDeveloperSlot(id)
		if err := httpUtils.XMLMarshal(w, &s); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// GetDeveloperSlotsHandler answers slots/developer, the developer levels the server has data for:
// none yet
func GetDeveloperSlotsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list := slot.PaginatedSlotList[slot.Slot]{}
		if err := httpUtils.XMLMarshal(w, &list); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// slotTypeWithID reports whether a level type is one the game knows by ID: user (published by a
// player) or developer (the game's own)
func slotTypeWithID(slotType string) bool {
	return slotType == "user" || slotType == "developer"
}

// PlaySlotHandler answers play/{slotType}/{id}, sent when a player starts a level. Plays have nowhere
// to be stored since the plays table was dropped, so they're acknowledged and dropped.
func PlaySlotHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := parseSlotID(r); !ok || !slotTypeWithID(r.PathValue("slotType")) {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid level")
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
