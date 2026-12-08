package db

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SetNpData replaces the friends and blocked players stored for userID with the given names
func SetNpData(conn *pgxpool.Conn, userID uuid.UUID, friends, blocked []string) error {
	ctx := context.Background()
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "DELETE FROM user_np_relations WHERE user_id = $1", userID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO user_np_relations (user_id, relation, username)
			 SELECT $1::uuid, 'friend'::np_relation, unnest($2::text[])
			 UNION
			 SELECT $1::uuid, 'blocked'::np_relation, unnest($3::text[])
			 ON CONFLICT DO NOTHING`,
			userID, friends, blocked)
		return err
	})
}

// GetNpData returns the names of the friends and blocked players stored for userID
func GetNpData(conn *pgxpool.Conn, userID uuid.UUID) (friends, blocked []string, err error) {
	rows, err := conn.Query(context.Background(),
		"SELECT relation::text, username FROM user_np_relations WHERE user_id = $1 ORDER BY username", userID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var relation, username string
		if err := rows.Scan(&relation, &username); err != nil {
			return nil, nil, err
		}
		if relation == "friend" {
			friends = append(friends, username)
		} else {
			blocked = append(blocked, username)
		}
	}
	return friends, blocked, rows.Err()
}
