package settings

import (
	"encoding/xml"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/npdata"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

const (
	// maxNpDataSize caps the request: thousands of names fit well within it
	maxNpDataSize = 512 * 1024
	// maxNpRelations caps how many friends, and how many blocked players, are kept per player
	maxNpRelations = 2000
	// maxNpNameLength is longer than any PSN or RPCN name
	maxNpNameLength = 64
)

// npNames keeps the distinct, non-empty names, up to maxNpRelations of them
func npNames(handles []npdata.NpHandle) []string {
	seen := make(map[string]struct{}, len(handles))
	names := make([]string, 0, len(handles))
	for _, h := range handles {
		name := strings.TrimSpace(h.Username)
		if name == "" || len(name) > maxNpNameLength {
			continue
		}
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
		if len(names) == maxNpRelations {
			break
		}
	}
	return names
}

// parseNpData reads the game's npdata and returns the names of the player's friends and blocked
// players
func parseNpData(body io.Reader) (friends, blocked []string, err error) {
	var data npdata.NpData
	if err := xml.NewDecoder(body).Decode(&data); err != nil {
		return nil, nil, err
	}
	return npNames(data.Friends), npNames(data.Blocked), nil
}

// NpDataEndpoint stores the PSN friends and blocked players the game sends after logging in, so
// matchmaking can use them
func NpDataEndpoint() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := utils.GetContextValue[auth.Session](r.Context(), "session")

		friends, blocked, err := parseNpData(http.MaxBytesReader(w, r.Body, maxNpDataSize))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				utils.HttpLog(w, http.StatusRequestEntityTooLarge, "npdata too large")
				return
			}
			utils.HttpLog(w, http.StatusBadRequest, "Invalid npdata")
			return
		}

		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		if err := db.SetNpData(conn, session.UserID, friends, blocked); err != nil {
			slog.Error("Failed to store npdata", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to store npdata")
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
