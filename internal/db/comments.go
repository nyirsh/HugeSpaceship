package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CommentLimit is the longest comment kept, in characters, as Refresh's
const CommentLimit = 4096

// ErrNotYourComment is a player deleting a comment they neither wrote nor received
var ErrNotYourComment = errors.New("not the comment's author, or its profile's or level's owner")

// Comment is a comment on a profile or level, with the thumbs it got and the viewer's own
type Comment struct {
	ID         int64  `db:"id"`
	Author     string `db:"author"`
	Message    string `db:"message"`
	PostedMs   int64  `db:"posted_ms"`
	ThumbsUp   int64  `db:"thumbs_up"`
	ThumbsDown int64  `db:"thumbs_down"`
	YourThumb  int64  `db:"your_thumb"`
}

// commentTables is where one kind of comment is kept: its table, its ratings' table, and the
// condition that picks one profile's or level's comments, on c, with $1 onwards
type commentTables struct {
	comments, ratings, target string
}

var (
	profileComments = commentTables{"profile_comments", "profile_comment_ratings", "c.profile_id = $1"}
	levelComments   = commentTables{"level_comments", "level_comment_ratings",
		"c.domain = $1::int AND c.slot_type = $2::slottype AND c.slot_id = $3::bigint"}
)

// LevelRef names a level the way comments, plays and scores do
type LevelRef struct {
	Domain uint
	Type   string // user or developer
	ID     uint64
}

func (l LevelRef) args() []any { return []any{l.Domain, l.Type, l.ID} }

// limitComment cuts a comment down to CommentLimit characters
func limitComment(message string) string {
	if runes := []rune(message); len(runes) > CommentLimit {
		return string(runes[:CommentLimit])
	}
	return message
}

// getComments returns a page of the target's comments, newest first, and how many there are in
// all. pageStart counts from 1.
func getComments(conn *pgxpool.Conn, t commentTables, target []any, viewer uuid.UUID, pageSize, pageStart uint64) ([]Comment, uint64, error) {
	ctx := context.Background()
	var total uint64
	err := conn.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(1) FROM %s AS c WHERE %s", t.comments, t.target), target...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	offset := uint64(0)
	if pageStart > 1 {
		offset = pageStart - 1
	}
	n := len(target)
	query := fmt.Sprintf(`
		SELECT c.id, u.username AS author, c.message,
		       (EXTRACT(EPOCH FROM c.posted_at) * 1000)::bigint AS posted_ms,
		       (SELECT COUNT(1) FROM %[2]s AS r WHERE r.comment_id = c.id AND r.rating = 1) AS thumbs_up,
		       (SELECT COUNT(1) FROM %[2]s AS r WHERE r.comment_id = c.id AND r.rating = -1) AS thumbs_down,
		       COALESCE((SELECT r.rating FROM %[2]s AS r
		                 WHERE r.comment_id = c.id AND r.user_id = $%[4]d), 0)::bigint AS your_thumb
		FROM %[1]s AS c JOIN users AS u ON u.id = c.author_id
		WHERE %[3]s
		ORDER BY c.posted_at DESC, c.id DESC LIMIT $%[5]d OFFSET $%[6]d`,
		t.comments, t.ratings, t.target, n+1, n+2, n+3)
	rows, err := conn.Query(ctx, query, append(target, viewer, pageSize, offset)...)
	if err != nil {
		return nil, 0, err
	}
	comments, err := pgx.CollectRows(rows, pgx.RowToStructByName[Comment])
	return comments, total, err
}

// rateComment gives a comment a player's thumb: 1 up, -1 down, 0 takes it back. A comment that
// doesn't exist gives pgx.ErrNoRows.
func rateComment(conn *pgxpool.Conn, t commentTables, commentID int64, user uuid.UUID, rating int) error {
	ctx := context.Background()
	var exists bool
	err := conn.QueryRow(ctx, fmt.Sprintf("SELECT EXISTS (SELECT 1 FROM %s WHERE id = $1)", t.comments), commentID).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return pgx.ErrNoRows
	}
	if rating == 0 {
		_, err := conn.Exec(ctx, fmt.Sprintf("DELETE FROM %s WHERE comment_id = $1 AND user_id = $2", t.ratings), commentID, user)
		return err
	}
	_, err = conn.Exec(ctx, fmt.Sprintf(
		`INSERT INTO %s (comment_id, user_id, rating) VALUES ($1, $2, $3)
		 ON CONFLICT (comment_id, user_id) DO UPDATE SET rating = EXCLUDED.rating`, t.ratings), commentID, user, rating)
	return err
}

// PostProfileComment leaves a comment on a profile
func PostProfileComment(conn *pgxpool.Conn, profile, author uuid.UUID, message string) error {
	_, err := conn.Exec(context.Background(),
		"INSERT INTO profile_comments (profile_id, author_id, message) VALUES ($1, $2, $3)",
		profile, author, limitComment(message))
	return err
}

// GetProfileComments returns a page of the comments on a profile, newest first, and how many there
// are in all. pageStart counts from 1.
func GetProfileComments(conn *pgxpool.Conn, profile, viewer uuid.UUID, pageSize, pageStart uint64) ([]Comment, uint64, error) {
	return getComments(conn, profileComments, []any{profile}, viewer, pageSize, pageStart)
}

// DeleteProfileComment deletes a comment on a profile, for its author or the profile's owner. A
// comment that doesn't exist on that profile gives pgx.ErrNoRows.
func DeleteProfileComment(conn *pgxpool.Conn, profile uuid.UUID, commentID int64, by uuid.UUID) error {
	ctx := context.Background()
	var author uuid.UUID
	err := conn.QueryRow(ctx, "SELECT author_id FROM profile_comments WHERE id = $1 AND profile_id = $2",
		commentID, profile).Scan(&author)
	if err != nil {
		return err
	}
	if by != author && by != profile {
		return ErrNotYourComment
	}
	_, err = conn.Exec(ctx, "DELETE FROM profile_comments WHERE id = $1", commentID)
	return err
}

// RateProfileComment gives a profile comment a player's thumb: 1 up, -1 down, 0 takes it back
func RateProfileComment(conn *pgxpool.Conn, commentID int64, user uuid.UUID, rating int) error {
	return rateComment(conn, profileComments, commentID, user, rating)
}

// PostLevelComment leaves a comment on a level. A published level must exist; the game's own
// levels always do. It reports whether the comment was kept.
func PostLevelComment(conn *pgxpool.Conn, level LevelRef, author uuid.UUID, message string) (bool, error) {
	tag, err := conn.Exec(context.Background(),
		`INSERT INTO level_comments (domain, slot_type, slot_id, author_id, message)
		 SELECT $1::int, $2::slottype, $3::bigint, $4::uuid, $5::text
		 WHERE $2::text <> 'user' OR EXISTS (SELECT 1 FROM slots WHERE id = $3::bigint AND published)`,
		level.Domain, level.Type, level.ID, author, limitComment(message))
	return tag.RowsAffected() > 0, err
}

// GetLevelComments returns a page of the comments on a level, newest first, and how many there are
// in all. pageStart counts from 1.
func GetLevelComments(conn *pgxpool.Conn, level LevelRef, viewer uuid.UUID, pageSize, pageStart uint64) ([]Comment, uint64, error) {
	return getComments(conn, levelComments, level.args(), viewer, pageSize, pageStart)
}

// CountLevelComments counts the comments on a level
func CountLevelComments(conn *pgxpool.Conn, level LevelRef) (uint64, error) {
	var count uint64
	err := conn.QueryRow(context.Background(),
		"SELECT COUNT(1) FROM level_comments AS c WHERE "+levelComments.target, level.args()...).Scan(&count)
	return count, err
}

// DeleteLevelComment deletes a comment on a level, for its author or the level's publisher. A
// comment that doesn't exist on that level gives pgx.ErrNoRows.
func DeleteLevelComment(conn *pgxpool.Conn, level LevelRef, commentID int64, by uuid.UUID) error {
	ctx := context.Background()
	var author uuid.UUID
	var publisher *uuid.UUID
	err := conn.QueryRow(ctx, `
		SELECT c.author_id, s.uploader FROM level_comments AS c
		LEFT JOIN slots AS s ON c.slot_type = 'user' AND s.id = c.slot_id
		WHERE c.id = $4 AND `+levelComments.target, append(level.args(), commentID)...).Scan(&author, &publisher)
	if err != nil {
		return err
	}
	if by != author && (publisher == nil || by != *publisher) {
		return ErrNotYourComment
	}
	_, err = conn.Exec(ctx, "DELETE FROM level_comments WHERE id = $1", commentID)
	return err
}

// RateLevelComment gives a level comment a player's thumb: 1 up, -1 down, 0 takes it back
func RateLevelComment(conn *pgxpool.Conn, commentID int64, user uuid.UUID, rating int) error {
	return rateComment(conn, levelComments, commentID, user, rating)
}
