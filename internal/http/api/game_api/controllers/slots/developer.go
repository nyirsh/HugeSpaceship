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

// parseDeveloperSlotID reads a developer level's ID from the path: a number above 0
func parseDeveloperSlotID(r *http.Request) (uint64, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	return id, err == nil && id != 0
}

// GetDeveloperSlotHandler answers s/developer/{id}
func GetDeveloperSlotHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseDeveloperSlotID(r)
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

// PlayDeveloperSlotHandler answers play/developer/{id}, sent when a player starts a developer
// level. Plays are only recorded for published levels, so this one is acknowledged and dropped.
func PlayDeveloperSlotHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := parseDeveloperSlotID(r); !ok {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid level id")
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
