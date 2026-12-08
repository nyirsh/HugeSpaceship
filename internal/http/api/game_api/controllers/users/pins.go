package users

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

// The game's pins update is a few hundred bytes of JSON
const maxPinsSize = 16 * 1024

// UpdatePinsHandler answers update_my_pins: the game sends the player's pins (progress, awards
// and profile pins) as JSON, and gets back the pins as the server now has them
func UpdatePinsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPinsSize))
		if err != nil {
			utils.HttpLog(w, http.StatusRequestEntityTooLarge, "Pins too large")
			return
		}
		var pins db.Pins
		if err := json.Unmarshal(body, &pins); err != nil {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid pins")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		if err := db.SavePins(conn, session.UserID, pins); errors.Is(err, db.ErrInvalidPins) {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid pins")
			return
		} else if err != nil {
			slog.Error("Failed to save pins", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to save pins")
			return
		}
		sendPins(w, r)
	}
}

// GetPinsHandler answers get_my_pins: the player's pins as the server has them
func GetPinsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sendPins(w, r)
	}
}

func sendPins(w http.ResponseWriter, r *http.Request) {
	conn, err := db.GetRequestConnection(r)
	if err != nil {
		panic(err)
	}
	session := utils.GetContextValue[auth.Session](r.Context(), "session")
	pins, err := db.GetPins(conn, session.UserID)
	if err != nil {
		slog.Error("Failed to get pins", slog.Any("error", err))
		utils.HttpLog(w, http.StatusInternalServerError, "Failed to get pins")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(pins); err != nil {
		slog.Error("Failed to send response", slog.Any("error", err))
	}
}

// ResetPinsHandler answers reset_pin_progress: the Vita posts a JSON array of the pins whose
// progress to clear, such as [3407183574], and gets back the pins as the server now has them.
// Neither Refresh nor Lighthouse has this route.
func ResetPinsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPinsSize))
		if err != nil {
			utils.HttpLog(w, http.StatusRequestEntityTooLarge, "Pins too large")
			return
		}
		var pinIDs []int64
		if err := json.Unmarshal(body, &pinIDs); err != nil {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid pins")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		if err := db.ResetPins(conn, session.UserID, pinIDs); err != nil {
			slog.Error("Failed to reset pins", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to reset pins")
			return
		}
		sendPins(w, r)
	}
}
