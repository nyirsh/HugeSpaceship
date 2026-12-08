package settings

import (
	"encoding/xml"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

// PrivacySettings says who can see a player's levels and profile: all (everyone), psn (PSN
// players only) or game (only in game, not on the website)
type PrivacySettings struct {
	XMLName           xml.Name `xml:"privacySettings"`
	LevelVisibility   string   `xml:"levelVisibility,omitempty"`
	ProfileVisibility string   `xml:"profileVisibility,omitempty"`
}

const defaultVisibility = "all"

func validVisibility(v string) bool {
	return v == "all" || v == "psn" || v == "game"
}

// withDefaults fills what was never set with all, as the game expects both
func (p PrivacySettings) withDefaults() PrivacySettings {
	if p.LevelVisibility == "" {
		p.LevelVisibility = defaultVisibility
	}
	if p.ProfileVisibility == "" {
		p.ProfileVisibility = defaultVisibility
	}
	return p
}

// parsePrivacySettings reads the game's update, which may hold only one of the two settings
func parsePrivacySettings(body io.Reader) (PrivacySettings, error) {
	var p PrivacySettings
	if err := xml.NewDecoder(io.LimitReader(body, 4096)).Decode(&p); err != nil {
		return p, err
	}
	if p.LevelVisibility != "" && !validVisibility(p.LevelVisibility) {
		return p, errors.New("invalid levelVisibility")
	}
	if p.ProfileVisibility != "" && !validVisibility(p.ProfileVisibility) {
		return p, errors.New("invalid profileVisibility")
	}
	return p, nil
}

func sendPrivacySettings(w http.ResponseWriter, r *http.Request, session auth.Session) {
	conn, err := db.GetRequestConnection(r)
	if err != nil {
		panic(err)
	}
	levels, profile, err := db.GetPrivacySettings(conn, session.UserID)
	if err != nil {
		slog.Error("Failed to get privacy settings", slog.Any("error", err))
		utils.HttpLog(w, http.StatusInternalServerError, "Failed to get privacy settings")
		return
	}
	settings := PrivacySettings{LevelVisibility: levels, ProfileVisibility: profile}.withDefaults()
	if err := utils.XMLMarshal(w, &settings); err != nil {
		slog.Error("Failed to send response", slog.Any("error", err))
	}
}

// GetPrivacySettingsHandler answers with the player's own privacy settings
func GetPrivacySettingsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sendPrivacySettings(w, r, utils.GetContextValue[auth.Session](r.Context(), "session"))
	}
}

// SetPrivacySettingsHandler updates the player's privacy settings, then answers with them all
func SetPrivacySettingsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		update, err := parsePrivacySettings(r.Body)
		if err != nil {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid privacy settings")
			return
		}

		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		err = db.SetPrivacySettings(conn, session.UserID, update.LevelVisibility, update.ProfileVisibility)
		if err != nil {
			slog.Error("Failed to set privacy settings", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to set privacy settings")
			return
		}
		sendPrivacySettings(w, r, session)
	}
}
