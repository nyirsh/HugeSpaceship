package db

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// HeartSlot adds a published level to a player's hearted levels. A level that doesn't exist, or
// one already hearted, changes nothing.
func HeartSlot(conn *pgxpool.Conn, owner uuid.UUID, slotID uint64) error {
	_, err := conn.Exec(context.Background(),
		`INSERT INTO hearts (slot_id, owner, heart_time) SELECT id, $2, now() FROM slots
		 WHERE id = $1 AND published ON CONFLICT DO NOTHING`, slotID, owner)
	return err
}

// UnheartSlot takes a level out of a player's hearted levels
func UnheartSlot(conn *pgxpool.Conn, owner uuid.UUID, slotID uint64) error {
	_, err := conn.Exec(context.Background(), "DELETE FROM hearts WHERE slot_id = $1 AND owner = $2", slotID, owner)
	return err
}

// QueueSlot adds a published level to a player's play-later queue. A level that doesn't exist, or
// one already queued, changes nothing.
func QueueSlot(conn *pgxpool.Conn, owner uuid.UUID, slotID uint64) error {
	_, err := conn.Exec(context.Background(),
		`INSERT INTO queued_slots (user_id, slot_id) SELECT $2, id FROM slots
		 WHERE id = $1 AND published ON CONFLICT DO NOTHING`, slotID, owner)
	return err
}

// UnqueueSlot takes a level out of a player's play-later queue
func UnqueueSlot(conn *pgxpool.Conn, owner uuid.UUID, slotID uint64) error {
	_, err := conn.Exec(context.Background(), "DELETE FROM queued_slots WHERE slot_id = $1 AND user_id = $2", slotID, owner)
	return err
}

// ClearQueue empties a player's play-later queue
func ClearQueue(conn *pgxpool.Conn, owner uuid.UUID) error {
	_, err := conn.Exec(context.Background(), "DELETE FROM queued_slots WHERE user_id = $1", owner)
	return err
}

// HeartUser adds a player, by name, to another's hearted players. A name nobody here has, the
// player themselves, or a player already hearted changes nothing.
func HeartUser(conn *pgxpool.Conn, owner uuid.UUID, username string) error {
	_, err := conn.Exec(context.Background(),
		`INSERT INTO favourite_users (user_id, target_id) SELECT $1, id FROM users
		 WHERE username = $2 AND id <> $1 ON CONFLICT DO NOTHING`, owner, username)
	return err
}

// UnheartUser takes a player, by name, out of another's hearted players
func UnheartUser(conn *pgxpool.Conn, owner uuid.UUID, username string) error {
	_, err := conn.Exec(context.Background(),
		`DELETE FROM favourite_users WHERE user_id = $1 AND target_id IN (SELECT id FROM users WHERE username = $2)`,
		owner, username)
	return err
}

// HeartedUsernames returns a page of the players a player has hearted, most recent first, and how
// many there are in all. pageStart counts from 1.
func HeartedUsernames(conn *pgxpool.Conn, owner uuid.UUID, pageSize, pageStart uint64) ([]string, uint64, error) {
	ctx := context.Background()
	var total uint64
	if err := conn.QueryRow(ctx, "SELECT COUNT(1) FROM favourite_users WHERE user_id = $1", owner).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := uint64(0)
	if pageStart > 1 {
		offset = pageStart - 1
	}
	rows, err := conn.Query(ctx,
		`SELECT u.username FROM favourite_users AS f JOIN users AS u ON u.id = f.target_id
		 WHERE f.user_id = $1 ORDER BY f.added_at DESC, u.username LIMIT $2 OFFSET $3`, owner, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, 0, err
		}
		names = append(names, name)
	}
	return names, total, rows.Err()
}
