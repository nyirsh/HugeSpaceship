package match

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/matching"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

// statusCode is how a /match answer starts: [{"StatusCode":200}], then a room if one was found
type statusCode struct {
	StatusCode int `json:"StatusCode"`
}

// PlayerFromRequest is who sent a request, as the room store knows players
func PlayerFromRequest(r *http.Request) matching.Player {
	session := utils.GetContextValue[auth.Session](r.Context(), "session")
	domain, _ := r.Context().Value("domain").(uint) // the game API's middleware always sets it
	return matching.Player{
		Username: session.Username, Domain: domain,
		Game: string(session.Game), Platform: string(session.Platform),
	}
}

// MatchmakingEndpoint answers /match, the game's messages about the room its player is in: which
// level they're in, who joined them, and searches for a room to dive into. It answers as Refresh
// does.
func MatchmakingEndpoint() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
		if err != nil {
			utils.HttpLog(w, http.StatusBadRequest, "Failed to read the match message")
			return
		}
		player := PlayerFromRequest(r)

		status := matching.StatusBadRequest
		var room *matching.RoomMatch
		method, data, err := matching.Parse(string(body))
		if err != nil {
			slog.Warn("Bad match message", slog.String("user", player.Username),
				slog.String("body", string(body)), slog.Any("error", err))
		} else {
			status, room = matching.Rooms.Execute(method, data, player)
			slog.Debug("Match message", slog.String("user", player.Username), slog.String("method", method),
				slog.Int("status", status), slog.String("body", string(body)))
			if status == matching.StatusBadRequest {
				slog.Warn("Match message rejected", slog.String("user", player.Username),
					slog.String("method", method), slog.String("body", string(body)))
			}
		}

		answer := []any{statusCode{StatusCode: status}}
		if room != nil {
			answer = append(answer, room)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(answer); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}
