package slots

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	httpUtils "github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/jackc/pgx/v5"
)

// parseDPadRating reads dpadrate's rating: -1 (thumbs down), 0 or 1 (thumbs up), with anything
// further out counted as the nearest, as Lighthouse does
func parseDPadRating(r *http.Request) (int, bool) {
	rating, err := strconv.Atoi(r.URL.Query().Get("rating"))
	if err != nil {
		return 0, false
	}
	return max(-1, min(1, rating)), true
}

// DPadRateHandler answers dpadrate/user/{id}?rating=, a player's thumbs up or down for a level
func DPadRateHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, idOK := parseSlotID(r)
		rating, ratingOK := parseDPadRating(r)
		if !idOK || !ratingOK {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid rating")
			return
		}

		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		if _, err := db.GetLevelOwner(conn, id); errors.Is(err, pgx.ErrNoRows) {
			httpUtils.HttpLog(w, http.StatusNotFound, "Level not found")
			return
		} else if err != nil {
			slog.Error("Failed to get level", slog.Uint64("id", id), slog.Any("error", err))
			httpUtils.HttpLog(w, http.StatusInternalServerError, levelFetchError)
			return
		}

		session := httpUtils.GetContextValue[auth.Session](r.Context(), "session")
		if err := db.SetThumb(conn, id, session.UserID, rating); err != nil {
			slog.Error("Failed to save rating", slog.Uint64("id", id), slog.Any("error", err))
			httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to save rating")
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
