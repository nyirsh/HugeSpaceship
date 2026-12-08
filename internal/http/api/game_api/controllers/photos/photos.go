package photos

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/common"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/photos"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type playerPhotos func(conn *pgxpool.Conn, user uuid.UUID, domain uint, pageSize, pageStart uint64) ([]photos.Photo, error)

// playerPhotosHandler answers a GET of photos/by or photos/with?user=, newest first. A player the
// server doesn't know has no photos: the Vita logs out on a 404.
func playerPhotosHandler(list playerPhotos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("user")
		if name == "" {
			utils.HttpLog(w, http.StatusBadRequest, "Missing user")
			return
		}
		start, size := lbp_xml.GetPage(r, 10, 100)

		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		result := []photos.Photo{}
		user, err := db.GetUserByName(conn, name, common.LBP2)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			slog.Error("Failed to look up user", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to get photos")
			return
		default:
			domain := utils.GetContextValue[uint](r.Context(), "domain")
			result, err = list(conn, user.ID, domain, size, start)
			if err != nil {
				slog.Error("Failed to get photos", slog.Any("error", err))
				utils.HttpLog(w, http.StatusInternalServerError, "Failed to get photos")
				return
			}
		}

		if err := utils.XMLMarshal(w, &photos.Photos{Photos: result}); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// GetPhotosByHandler answers photos/by?user=: the photos a player took
func GetPhotosByHandler() http.HandlerFunc {
	return playerPhotosHandler(db.GetPhotosBy)
}

// GetPhotosWithHandler answers photos/with?user=: the photos a player is in
func GetPhotosWithHandler() http.HandlerFunc {
	return playerPhotosHandler(db.GetPhotosWith)
}
