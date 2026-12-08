package db

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CommentLimit is the longest comment kept, in characters, as Refresh's
const CommentLimit = 4096

// ErrNotYourComment is a player deleting a comment they neither wrote nor received
var ErrNotYourComment = errors.New("not the comment's author or profile")

// ProfileComment is a comment on a player's profile, with the thumbs it got and the viewer's own
type ProfileComment struct {
	ID         int64  `db:"id"`
	Author     string `db:"author"`
	Message    string `db:"message"`
	PostedMs   int64  `db:"posted_ms"`
	ThumbsUp   int64  `db:"thumbs_up"`
	ThumbsDown int64  `db:"thumbs_down"`
	YourThumb  int64  `db:"your_thumb"`
}

// limitComment cuts a comment down to CommentLimit characters
func limitComment(message string) string {
	if runes := []rune(message); len(runes) > CommentLimit {
		return string(runes[:CommentLimit])
	}
	return message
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
func GetProfileComments(conn *pgxpool.Conn, profile, viewer uuid.UUID, pageSize, pageStart uint64) ([]ProfileComment, uint64, error) {
	ctx := context.Background()
	var total uint64
	if err := conn.QueryRow(ctx, "SELECT COUNT(1) FROM profile_comments WHERE profile_id = $1", profile).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := uint64(0)
	if pageStart > 1 {
		offset = pageStart - 1
	}
	rows, err := conn.Query(ctx, `
		SELECT c.id, u.username AS author, c.message,
		       (EXTRACT(EPOCH FROM c.posted_at) * 1000)::bigint AS posted_ms,
		       (SELECT COUNT(1) FROM profile_comment_ratings AS r WHERE r.comment_id = c.id AND r.rating = 1) AS thumbs_up,
		       (SELECT COUNT(1) FROM profile_comment_ratings AS r WHERE r.comment_id = c.id AND r.rating = -1) AS thumbs_down,
		       COALESCE((SELECT r.rating FROM profile_comment_ratings AS r
		                 WHERE r.comment_id = c.id AND r.user_id = $2), 0)::bigint AS your_thumb
		FROM profile_comments AS c JOIN users AS u ON u.id = c.author_id
		WHERE c.profile_id = $1
		ORDER BY c.posted_at DESC, c.id DESC LIMIT $3 OFFSET $4`, profile, viewer, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	comments, err := pgx.CollectRows(rows, pgx.RowToStructByName[ProfileComment])
	return comments, total, err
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

// RateProfileComment gives a comment a player's thumb: 1 up, -1 down, 0 takes it back. A comment
// that doesn't exist gives pgx.ErrNoRows.
func RateProfileComment(conn *pgxpool.Conn, commentID int64, user uuid.UUID, rating int) error {
	ctx := context.Background()
	var exists bool
	if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM profile_comments WHERE id = $1)", commentID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return pgx.ErrNoRows
	}
	if rating == 0 {
		_, err := conn.Exec(ctx, "DELETE FROM profile_comment_ratings WHERE comment_id = $1 AND user_id = $2", commentID, user)
		return err
	}
	_, err := conn.Exec(ctx,
		`INSERT INTO profile_comment_ratings (comment_id, user_id, rating) VALUES ($1, $2, $3)
		 ON CONFLICT (comment_id, user_id) DO UPDATE SET rating = EXCLUDED.rating`, commentID, user, rating)
	return err
}
