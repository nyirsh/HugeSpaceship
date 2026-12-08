package users

import (
	"encoding/xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"io"
	"log/slog"
	"net/http"
)

func UpdateUserHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}

		session := utils.GetContextValue[auth.Session](r.Context(), "session")

		// The profile and the planets come in one <user> body, so read it once and parse it twice
		body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
		if err != nil {
			utils.HttpLog(w, http.StatusBadRequest, "Failed to read the update")
			return
		}
		userUpdate := new(lbp_xml.UpdateUser)
		planetUpdate := new(lbp_xml.PlanetUpdate)
		if err := xml.Unmarshal(body, userUpdate); err != nil {
			slog.Error("Failed to unmarshal XML", "err", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := xml.Unmarshal(body, planetUpdate); err != nil {
			slog.Debug("Failed to unmarshal planet update XML", "err", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if planetUpdate.Planets != "" || planetUpdate.CCPlanet != "" {
			err := db.UpdatePlanet(conn, session.UserID, planetUpdate, session.Game)
			if err != nil {
				utils.HttpLog(w, http.StatusBadRequest, "failed to update user")
				return
			}
		}

		err = db.UpdateUser(conn, session.UserID, userUpdate)
		if err != nil {
			slog.Error("Failed to update user", "err", err)
			utils.HttpLog(w, http.StatusBadRequest, "failed to update user")
			return
		}
	}
}
