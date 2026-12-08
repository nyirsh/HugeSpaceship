package db

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Reasons a review is refused, as Refresh refuses them
var (
	ErrNotPlayed       = errors.New("the player hasn't played the level")
	ErrOwnLevel        = errors.New("players can't review or rate their own levels")
	ErrOwnReview       = errors.New("players can't rate their own reviews")
	ErrNotLevelCreator = errors.New("only a review's author or the level's creator deletes it")
)

// Review is a review of a level, with the reviewer's thumb for the level, the thumbs the review got
// and the viewer's own
type Review struct {
	ID         int64    `db:"id"`
	LevelID    int64    `db:"slot_id"`
	Reviewer   string   `db:"reviewer"`
	Message    string   `db:"message"`
	Labels     []string `db:"labels"`
	PostedMs   int64    `db:"posted_ms"`
	DeletedBy  *string  `db:"deleted_by"` // moderator or level_author, or nil
	Thumb      int64    `db:"thumb"`
	ThumbsUp   int64    `db:"thumbs_up"`
	ThumbsDown int64    `db:"thumbs_down"`
	YourThumb  int64    `db:"your_thumb"`
}

// reviewSQL selects reviews, as r, for the viewer $1
const reviewSQL = `
	SELECT r.id, r.slot_id::bigint, u.username AS reviewer, r.message, r.labels,
	       (EXTRACT(EPOCH FROM r.posted_at) * 1000)::bigint AS posted_ms, r.deleted_by,
	       COALESCE((SELECT CASE WHEN t.down THEN -1 ELSE 1 END FROM thumbs AS t
	                 WHERE t.slot_id = r.slot_id AND t.owner = r.author_id LIMIT 1), 0)::bigint AS thumb,
	       (SELECT COUNT(1) FROM review_ratings AS rr WHERE rr.review_id = r.id AND rr.rating = 1) AS thumbs_up,
	       (SELECT COUNT(1) FROM review_ratings AS rr WHERE rr.review_id = r.id AND rr.rating = -1) AS thumbs_down,
	       COALESCE((SELECT rr.rating FROM review_ratings AS rr
	                 WHERE rr.review_id = r.id AND rr.user_id = $1), 0)::bigint AS your_thumb
	FROM reviews AS r JOIN users AS u ON u.id = r.author_id`

func pageOffset(pageStart uint64) uint64 {
	if pageStart > 1 {
		return pageStart - 1
	}
	return 0
}

func collectReviews(conn *pgxpool.Conn, query string, args ...any) ([]Review, error) {
	rows, err := conn.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Review])
}

// GetLevelReviews returns a page of the reviews of a published level, newest first. pageStart
// counts from 1.
func GetLevelReviews(conn *pgxpool.Conn, levelID uint64, viewer uuid.UUID, pageSize, pageStart uint64) ([]Review, error) {
	return collectReviews(conn, reviewSQL+`
		JOIN slots AS s ON s.id = r.slot_id
		WHERE r.slot_id = $2 AND s.published
		ORDER BY r.posted_at DESC, r.id DESC LIMIT $3 OFFSET $4`,
		viewer, levelID, pageSize, pageOffset(pageStart))
}

// GetUserReviews returns a page of the reviews a player wrote of published levels on a domain,
// newest first. pageStart counts from 1.
func GetUserReviews(conn *pgxpool.Conn, domain uint, reviewer, viewer uuid.UUID, pageSize, pageStart uint64) ([]Review, error) {
	return collectReviews(conn, reviewSQL+`
		JOIN slots AS s ON s.id = r.slot_id
		WHERE r.author_id = $2 AND s.domain = $3 AND s.published
		ORDER BY r.posted_at DESC, r.id DESC LIMIT $4 OFFSET $5`,
		viewer, reviewer, domain, pageSize, pageOffset(pageStart))
}

// GetYourReview returns the viewer's own review of a level, or nil if they haven't written one
func GetYourReview(conn *pgxpool.Conn, levelID uint64, viewer uuid.UUID) (*Review, error) {
	reviews, err := collectReviews(conn, reviewSQL+" WHERE r.slot_id = $2 AND r.author_id = $1", viewer, levelID)
	if err != nil || len(reviews) == 0 {
		return nil, err
	}
	return &reviews[0], nil
}

// levelForReview finds a published level's creator, and whether the player has played it. A level
// that isn't published gives pgx.ErrNoRows.
func levelForReview(ctx context.Context, tx pgx.Tx, levelID uint64, player uuid.UUID) (creator uuid.UUID, played bool, err error) {
	err = tx.QueryRow(ctx, `
		SELECT s.uploader, EXISTS (SELECT 1 FROM plays AS p
		       WHERE p.domain = s.domain AND p.slot_type = 'user' AND p.slot_id = s.id AND p.user_id = $2)
		FROM slots AS s WHERE s.id = $1 AND s.published`, levelID, player).Scan(&creator, &played)
	return
}

// PostReview writes, or rewrites, a player's review of a published level, and sets their thumb for
// the level from it (1 up, -1 down, 0 neither), as Refresh does. The player must have played the
// level, and can't review their own. A rewritten review is no longer deleted.
func PostReview(conn *pgxpool.Conn, levelID uint64, author uuid.UUID, message string, labels []string, thumb int) error {
	ctx := context.Background()
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		creator, played, err := levelForReview(ctx, tx, levelID, author)
		switch {
		case err != nil:
			return err
		case creator == author:
			return ErrOwnLevel
		case !played:
			return ErrNotPlayed
		}
		if labels == nil {
			labels = []string{}
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO reviews (slot_id, author_id, message, labels) VALUES ($1, $2, $3, $4)
			ON CONFLICT (slot_id, author_id) DO UPDATE
			SET message = EXCLUDED.message, labels = EXCLUDED.labels, updated_at = now(), deleted_by = NULL`,
			levelID, author, limitComment(message), labels)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM thumbs WHERE slot_id = $1 AND owner = $2", levelID, author); err != nil {
			return err
		}
		if thumb == 0 {
			return nil
		}
		_, err = tx.Exec(ctx, "INSERT INTO thumbs (slot_id, owner, thumb_up_time, down) VALUES ($1, $2, now(), $3)",
			levelID, author, thumb < 0)
		return err
	})
}

// reviewOf finds a player's review of a level. One that doesn't exist gives pgx.ErrNoRows.
func reviewOf(conn *pgxpool.Conn, levelID uint64, reviewer string) (id int64, author, creator uuid.UUID, err error) {
	err = conn.QueryRow(context.Background(), `
		SELECT r.id, r.author_id, s.uploader FROM reviews AS r
		JOIN users AS u ON u.id = r.author_id JOIN slots AS s ON s.id = r.slot_id
		WHERE r.slot_id = $1 AND u.username = $2`, levelID, reviewer).Scan(&id, &author, &creator)
	return
}

// RateReview gives a player's review of a level another player's thumb: 1 up, -1 down, 0 takes it
// back. A review that doesn't exist gives pgx.ErrNoRows.
func RateReview(conn *pgxpool.Conn, levelID uint64, reviewer string, user uuid.UUID, rating int) error {
	id, author, _, err := reviewOf(conn, levelID, reviewer)
	if err != nil {
		return err
	}
	if author == user {
		return ErrOwnReview
	}
	ctx := context.Background()
	if rating == 0 {
		_, err := conn.Exec(ctx, "DELETE FROM review_ratings WHERE review_id = $1 AND user_id = $2", id, user)
		return err
	}
	_, err = conn.Exec(ctx, `
		INSERT INTO review_ratings (review_id, user_id, rating) VALUES ($1, $2, $3)
		ON CONFLICT (review_id, user_id) DO UPDATE SET rating = EXCLUDED.rating`, id, user, rating)
	return err
}

// DeleteReview deletes a player's review of a level. Its author deletes it outright; the level's
// creator marks it deleted by them, as Lighthouse does, and the game shows it as deleted. Anyone else
// gets ErrNotLevelCreator, and a review that doesn't exist gives pgx.ErrNoRows.
func DeleteReview(conn *pgxpool.Conn, levelID uint64, reviewer string, by uuid.UUID) error {
	id, author, creator, err := reviewOf(conn, levelID, reviewer)
	if err != nil {
		return err
	}
	ctx := context.Background()
	switch by {
	case author:
		_, err = conn.Exec(ctx, "DELETE FROM reviews WHERE id = $1", id)
	case creator:
		_, err = conn.Exec(ctx, "UPDATE reviews SET deleted_by = 'level_author' WHERE id = $1", id)
	default:
		err = ErrNotLevelCreator
	}
	return err
}
