package controllers

import (
	"log/slog"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

// PlanetStatsHandler answers planetStats, the level and team pick totals the game shows on the
// earth: levels published for the player's platform, and how many of them admins picked.
func PlanetStatsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		domain := utils.GetContextValue[uint](r.Context(), "domain")
		count, err := db.CountPublishedSlots(conn, domain)
		if err != nil {
			slog.Error("Failed to count levels", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to count levels")
			return
		}
		picks, err := db.CountTeamPicks(conn, domain)
		if err != nil {
			slog.Error("Failed to count team picks", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to count levels")
			return
		}
		if err := utils.XMLMarshal(w, &lbp_xml.PlanetStats{SlotsCount: count, TeamPicksCount: picks}); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}
