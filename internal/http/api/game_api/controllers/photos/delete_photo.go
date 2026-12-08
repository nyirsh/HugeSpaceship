package photos

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/jackc/pgx/v5"
)

// DeletePhotoHandler answers deletePhoto/{id}: the player who took a photo deletes it. Anyone else
// gets 401, and a photo that isn't there 404, as Refresh answers.
func DeletePhotoHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid photo")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		err = db.DeletePhoto(conn, id, session.UserID)
		switch {
		case err == nil:
		case errors.Is(err, pgx.ErrNoRows):
			utils.HttpLog(w, http.StatusNotFound, "No such photo")
		case errors.Is(err, db.ErrNotYourPhoto):
			slog.Warn("Player tried to delete someone else's photo", slog.String("user", session.Username), slog.Int64("photo", id))
			utils.HttpLog(w, http.StatusUnauthorized, err.Error())
		default:
			slog.Error("Failed to delete photo", slog.Int64("photo", id), slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to delete photo")
		}
	}
}
