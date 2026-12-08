package slots

import (
	"encoding/xml"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/matching"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	httpUtils "github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

// DeveloperSlot is one of the game's own levels (story levels and the like), which the game knows
// by its ID alone. The server keeps who is playing them and their comments, and their other counts
// are all 0.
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
	return DeveloperSlot{Type: "developer", ID: id,
		CommentsEnabled: slot.LevelFeatures.Comments, ReviewsEnabled: slot.LevelFeatures.Reviews}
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
		domain, _ := r.Context().Value("domain").(uint) // the game API's middleware always sets it
		s.PlayerCount = uint64(matching.Rooms.PlayersInLevel(domain, matching.SlotStory, int(id)))
		if conn, err := db.GetRequestConnection(r); err == nil {
			s.CommentCount, err = db.CountLevelComments(conn, db.LevelRef{Domain: domain, Type: "developer", ID: id})
			if err != nil {
				slog.Error("Failed to count comments", slog.Any("error", err))
			}
			s.PhotoCount, err = db.CountLevelPhotos(conn, db.LevelRef{Domain: domain, Type: "developer", ID: id})
			if err != nil {
				slog.Error("Failed to count photos", slog.Any("error", err))
			}
		}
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

// PlaySlotHandler answers play/{slotType}/{id}, sent when a player starts a level, and counts the
// play. A user level that doesn't exist isn't counted, but still gets a 200.
func PlaySlotHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseSlotID(r)
		slotType := r.PathValue("slotType")
		if !ok || !slotTypeWithID(slotType) {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid level")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := httpUtils.GetContextValue[auth.Session](r.Context(), "session")
		domain := httpUtils.GetContextValue[uint](r.Context(), "domain")
		if err := db.RecordPlay(conn, domain, slotType, id, session.UserID); err != nil {
			slog.Error("Failed to count a play", slog.Any("error", err))
			httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to count the play")
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
