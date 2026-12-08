package photos

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/photos"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/jackc/pgx/v5"
)

// GetSlotPhotosHandler answers photos/{slotType}/{id}: the photos taken in a level, newest first.
// With ?by=, only the photos that player took there, as Refresh answers; a player who isn't there
// took none.
func GetSlotPhotosHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slotType := r.PathValue("slotType")
		id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
		if err != nil || id == 0 || (slotType != "user" && slotType != "developer") {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid level")
			return
		}
		start, size := lbp_xml.GetPage(r, 10, 100)

		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		domain := utils.GetContextValue[uint](r.Context(), "domain")
		var list []photos.Photo
		if by := r.URL.Query().Get("by"); by != "" {
			author, lookupErr := db.UserIDByName(conn, by)
			if errors.Is(lookupErr, pgx.ErrNoRows) {
				sendPhotos(w, nil)
				return
			} else if lookupErr != nil {
				slog.Error("Failed to get player", slog.Any("error", lookupErr))
				utils.HttpLog(w, http.StatusInternalServerError, "Failed to get photos")
				return
			}
			list, err = db.GetSlotPhotosBy(conn, slotType, id, author, domain, size, start)
		} else {
			list, err = db.GetSlotPhotos(conn, slotType, id, domain, size, start)
		}
		if err != nil {
			slog.Error("Failed to get photos", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to get photos")
			return
		}
		sendPhotos(w, list)
	}
}

func sendPhotos(w http.ResponseWriter, list []photos.Photo) {
	if err := utils.XMLMarshal(w, &photos.Photos{Photos: list}); err != nil {
		slog.Error("Failed to send response", slog.Any("error", err))
	}
}
