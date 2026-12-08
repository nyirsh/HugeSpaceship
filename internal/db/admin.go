package db

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Roles a player can have. Admins pick levels for Team Picks.
const (
	RolePlayer = "player"
	RoleAdmin  = "admin"
)

// ErrNoToken is a web API request whose token isn't one the server gave out
var ErrNoToken = errors.New("no such API token")

// TokenUser is who an API token belongs to
type TokenUser struct {
	ID       uuid.UUID
	Username string
	Role     string
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// SetRole sets a player's role. A player who doesn't exist gives pgx.ErrNoRows.
func SetRole(conn *pgxpool.Conn, username, role string) error {
	tag, err := conn.Exec(context.Background(), "UPDATE users SET role = $2::user_role WHERE username = $1", username, role)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// CreateToken makes a new API token for a player, named so it can be told apart, and returns it.
// Only its hash is kept, so it can't be shown again. A player who doesn't exist gives pgx.ErrNoRows.
func CreateToken(conn *pgxpool.Conn, username, name string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	tag, err := conn.Exec(context.Background(), `
		INSERT INTO api_tokens (token_hash, user_id, name) SELECT $1, id, $3 FROM users WHERE username = $2`,
		hashToken(token), username, name)
	if err == nil && tag.RowsAffected() == 0 {
		return "", pgx.ErrNoRows
	}
	return token, err
}

// RevokeTokens deletes every API token a player has, and returns how many there were
func RevokeTokens(conn *pgxpool.Conn, username string) (int64, error) {
	tag, err := conn.Exec(context.Background(),
		"DELETE FROM api_tokens WHERE user_id = (SELECT id FROM users WHERE username = $1)", username)
	return tag.RowsAffected(), err
}

// UserByToken finds who an API token belongs to, and notes that it was used
func UserByToken(conn *pgxpool.Conn, token string) (TokenUser, error) {
	var user TokenUser
	err := conn.QueryRow(context.Background(), `
		UPDATE api_tokens AS t SET last_used_at = $2 FROM users AS u
		WHERE t.token_hash = $1 AND u.id = t.user_id
		RETURNING u.id, u.username, u.role::text`, hashToken(token), time.Now()).Scan(&user.ID, &user.Username, &user.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return user, ErrNoToken
	}
	return user, err
}

// SetTeamPick picks a published level for Team Picks, crediting the admin, or takes the pick away.
// A level that isn't published gives pgx.ErrNoRows.
func SetTeamPick(conn *pgxpool.Conn, levelID uint64, picked bool, by uuid.UUID) error {
	// Picking a picked level again keeps its first pick, so it keeps its place in Team Picks
	query := `UPDATE slots SET team_picked_by = CASE WHEN team_picked_at IS NULL THEN $2 ELSE team_picked_by END,
	                           team_picked_at = COALESCE(team_picked_at, now())
	          WHERE id = $1 AND published`
	args := []any{levelID, by}
	if !picked {
		query = "UPDATE slots SET team_picked_at = NULL, team_picked_by = NULL WHERE id = $1 AND published"
		args = args[:1]
	}
	tag, err := conn.Exec(context.Background(), query, args...)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// CountTeamPicks counts the picked levels published on a platform domain
func CountTeamPicks(conn *pgxpool.Conn, domain uint) (uint64, error) {
	var count uint64
	err := conn.QueryRow(context.Background(),
		"SELECT COUNT(1) FROM slots WHERE domain = $1 AND published AND team_picked_at IS NOT NULL", domain).Scan(&count)
	return count, err
}
