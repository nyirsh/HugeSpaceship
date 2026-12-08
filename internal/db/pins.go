package db

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pins is the game's pins JSON. progress and awards are flat lists of pin ID, value pairs, and
// profile_pins the up to three pins shown on the player's profile.
type Pins struct {
	Progress    []int64 `json:"progress"`
	Awards      []int64 `json:"awards"`
	ProfilePins []int64 `json:"profile_pins"`
}

// MaxProfilePins is how many pins a profile shows
const MaxProfilePins = 3

// ErrInvalidPins is a pins update that can't be read: a list of pairs with an odd length, or too
// many profile pins
var ErrInvalidPins = errors.New("invalid pins")

// pinValues merges progress and awards into one value per pin, the highest of them, as Refresh does
func (p Pins) pinValues() (map[int64]int64, error) {
	values := map[int64]int64{}
	for _, list := range [][]int64{p.Progress, p.Awards} {
		if len(list)%2 != 0 {
			return nil, ErrInvalidPins
		}
		for i := 0; i < len(list); i += 2 {
			if value, seen := values[list[i]]; !seen || list[i+1] > value {
				values[list[i]] = list[i+1]
			}
		}
	}
	return values, nil
}

// SavePins merges a pins update into a player's: a pin's value only goes up, and the profile pins
// are replaced when the update has any
func SavePins(conn *pgxpool.Conn, player uuid.UUID, pins Pins) error {
	values, err := pins.pinValues()
	if err != nil {
		return err
	}
	if len(pins.ProfilePins) > MaxProfilePins {
		return ErrInvalidPins
	}
	ctx := context.Background()
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		for pin, value := range values {
			if _, err := tx.Exec(ctx,
				`INSERT INTO user_pins (user_id, pin_id, value) VALUES ($1, $2, $3)
				 ON CONFLICT (user_id, pin_id) DO UPDATE SET value = GREATEST(user_pins.value, EXCLUDED.value)`,
				player, pin, value); err != nil {
				return err
			}
		}
		if len(pins.ProfilePins) > 0 {
			if _, err := tx.Exec(ctx, "UPDATE users SET profile_pins = $2 WHERE id = $1", player, pins.ProfilePins); err != nil {
				return err
			}
		}
		return nil
	})
}

// GetPins returns a player's pins: their values as both progress and awards, which the game takes
// either way, and no profile pins, which the game ignores here (both as Refresh does)
func GetPins(conn *pgxpool.Conn, player uuid.UUID) (Pins, error) {
	rows, err := conn.Query(context.Background(),
		"SELECT pin_id, value FROM user_pins WHERE user_id = $1 ORDER BY pin_id", player)
	if err != nil {
		return Pins{}, err
	}
	defer rows.Close()
	list := []int64{}
	for rows.Next() {
		var pin, value int64
		if err := rows.Scan(&pin, &value); err != nil {
			return Pins{}, err
		}
		list = append(list, pin, value)
	}
	return Pins{Progress: list, Awards: list, ProfilePins: []int64{}}, rows.Err()
}

// ResetPins clears the progress of some of a player's pins
func ResetPins(conn *pgxpool.Conn, player uuid.UUID, pinIDs []int64) error {
	_, err := conn.Exec(context.Background(), "DELETE FROM user_pins WHERE user_id = $1 AND pin_id = ANY($2)", player, pinIDs)
	return err
}
