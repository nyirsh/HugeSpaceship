package slots

import (
	"encoding/xml"
	"errors"
	"log/slog"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/db/query_builder"
	"github.com/HugeSpaceship/HugeSpaceship/internal/db/query_builder/query_types/slot_filter"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	httpUtils "github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type slotListChange func(conn *pgxpool.Conn, owner uuid.UUID, slotID uint64) error

// slotListChangeHandler answers the game adding a level to, or taking one out of, one of the
// player's lists: {slotType}/{id}. Developer levels have no row to list, so they're acknowledged
// and dropped, as are levels that don't exist: the Vita crashes on a 404 here.
func slotListChangeHandler(change slotListChange) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseSlotID(r)
		if !ok || !slotTypeWithID(r.PathValue("slotType")) {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid level")
			return
		}
		if r.PathValue("slotType") == "user" {
			conn, err := db.GetRequestConnection(r)
			if err != nil {
				panic(err)
			}
			session := httpUtils.GetContextValue[auth.Session](r.Context(), "session")
			if err := change(conn, session.UserID, id); err != nil {
				slog.Error("Failed to change a level list", slog.Any("error", err))
				httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to change the list")
				return
			}
		}
		w.WriteHeader(http.StatusOK)
	}
}

// HeartSlotHandler answers favourite/slot/{slotType}/{id}
func HeartSlotHandler() http.HandlerFunc { return slotListChangeHandler(db.HeartSlot) }

// UnheartSlotHandler answers unfavourite/slot/{slotType}/{id}
func UnheartSlotHandler() http.HandlerFunc { return slotListChangeHandler(db.UnheartSlot) }

// QueueSlotHandler answers lolcatftw/add/{slotType}/{id}
func QueueSlotHandler() http.HandlerFunc { return slotListChangeHandler(db.QueueSlot) }

// UnqueueSlotHandler answers lolcatftw/remove/{slotType}/{id}
func UnqueueSlotHandler() http.HandlerFunc { return slotListChangeHandler(db.UnqueueSlot) }

// ClearQueueHandler answers lolcatftw/clear
func ClearQueueHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := httpUtils.GetContextValue[auth.Session](r.Context(), "session")
		if err := db.ClearQueue(conn, session.UserID); err != nil {
			slog.Error("Failed to clear the queue", slog.Any("error", err))
			httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to clear the queue")
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

// PlayerSlotList is a page of one of a player's level lists, under the root element the game asks
// for (favouriteSlots, or slots for the queue)
type PlayerSlotList struct {
	XMLName   xml.Name
	Total     uint64            `xml:"total,attr"`
	HintStart uint64            `xml:"hint_start,attr"`
	Slots     []slot.SearchSlot `xml:"slot"`
}

// playerSlotListHandler answers {list}/{username}: the levels in that player's list, as root. A
// player the server doesn't know has an empty list.
func playerSlotListHandler(root string, newFilter func(owner uuid.UUID) slot_filter.PlayerListFilter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start, size := lbp_xml.GetPage(r, 30, 100)
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		list := PlayerSlotList{XMLName: xml.Name{Local: root}, Slots: []slot.SearchSlot{}}
		owner, err := db.UserIDByName(conn, r.PathValue("username"))
		switch {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			slog.Error("Failed to look up user", slog.Any("error", err))
			httpUtils.HttpLog(w, http.StatusInternalServerError, levelFetchError)
			return
		default:
			pageData := lbp_xml.PaginationData{
				Domain: httpUtils.GetContextValue[uint](r.Context(), "domain"),
				Start:  uint(start),
				Size:   uint(size),
				Labels: lbp_xml.LabelFilters(r),
			}
			if session, ok := r.Context().Value("session").(auth.Session); ok {
				pageData.Viewer = session.UserID
			}
			found, err := query_builder.RunQuery(conn, newFilter(owner), pageData)
			if err != nil {
				slog.Error("Failed to get levels", slog.Any("error", err))
				httpUtils.HttpLog(w, http.StatusInternalServerError, levelFetchError)
				return
			}
			list.Total, list.HintStart = found.Total, found.HintStart
			if found.Slots != nil {
				list.Slots = found.Slots
			}
		}
		if err := httpUtils.XMLMarshal(w, &list); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// HeartedSlotsHandler answers favouriteSlots/{username}
func HeartedSlotsHandler() http.HandlerFunc {
	return playerSlotListHandler("favouriteSlots", slot_filter.NewHeartedSlotsFilter)
}

// QueuedSlotsHandler answers slots/lolcatftw/{username}
func QueuedSlotsHandler() http.HandlerFunc {
	return playerSlotListHandler("slots", slot_filter.NewQueuedSlotsFilter)
}
