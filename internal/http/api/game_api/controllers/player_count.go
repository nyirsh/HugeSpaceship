package controllers

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

// TotalPlayerCountHandler answers totalPlayerCount, shown on the game's start screen: how many
// players are online, in plain text
func TotalPlayerCountHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		count, err := db.CountActivePlayers(conn)
		if err != nil {
			slog.Error("Failed to count players", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to count players")
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(strconv.FormatInt(count, 10)))
	}
}
