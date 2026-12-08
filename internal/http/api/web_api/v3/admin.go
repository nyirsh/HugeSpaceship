package v3

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/web_api/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// adminRoutes are the routes only admins may use, as Refresh's admin API names them
func adminRoutes(r chi.Router) {
	r.Use(middleware.WebAuthMiddleware(db.RoleAdmin))
	r.Post("/levels/id/{id}/teamPick", teamPickHandler(true))
	r.Post("/levels/id/{id}/removeTeamPick", teamPickHandler(false))
}

// teamPickHandler picks a published level for Team Picks, or takes the pick away. A level that
// isn't published gets 404.
func teamPickHandler(picked bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
		if err != nil || id == 0 {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid level ID")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		admin, _ := middleware.User(r)
		err = db.SetTeamPick(conn, id, picked, admin.ID)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			middleware.WriteError(w, http.StatusNotFound, "Level not found")
			return
		case err != nil:
			slog.Error("Failed to set team pick", slog.Uint64("level", id), slog.Any("error", err))
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to set team pick")
			return
		}
		slog.Info("Team pick changed", slog.String("admin", admin.Username), slog.Uint64("level", id), slog.Bool("picked", picked))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
	}
}
