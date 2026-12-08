package users

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

// The game's pins update is a few hundred bytes of JSON
const maxPinsSize = 16 * 1024

// UpdatePinsHandler answers update_my_pins: the game sends the player's pins (progress, awards
// and profile pins) as JSON and expects them back. They aren't stored yet, so the game's own copy
// is echoed, which it accepts as saved.
func UpdatePinsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPinsSize))
		if err != nil {
			utils.HttpLog(w, http.StatusRequestEntityTooLarge, "Pins too large")
			return
		}
		if !json.Valid(body) {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid pins")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}
}

// GetPinsHandler answers get_my_pins, the player's pins as the server keeps them. Pins aren't kept
// yet, so the lists are empty: the game only raises its own progress from these, as Refresh notes,
// so nothing is lost.
func GetPinsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"progress":[],"awards":[],"profile_pins":[]}`))
	}
}
