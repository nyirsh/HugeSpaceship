package db

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ActivityEvent is one thing a player did, for recent activity. Level events have a SlotType and
// SlotID; heart_user has the hearted player's name as Target.
type ActivityEvent struct {
	Type      string // publish_level, mm_pick_level, heart_level, dpad_rate_level, play_level, score or heart_user
	Timestamp int64  // milliseconds
	Actor     string
	SlotType  string
	SlotID    uint64
	Target    string
	Count     int   // play_level and score: the number of players
	Score     int64 // score
	Republish bool  // publish_level
}

// ActivityQuery picks events from before Before and from Since on, in one domain, leaving out
// those by or about the Excluded players and, when ExcludeLevelsOf is set, those on their levels
type ActivityQuery struct {
	Domain          uint
	Before, Since   time.Time
	Excluded        []string
	ExcludeLevelsOf uuid.UUID
	Limit           int
}

// activitySQL gathers every kind of event the server keeps. $1 is the domain, $2 and $3 the window
// (before, since), $4 the excluded names, $5 the player whose levels to leave out (NULL for none)
// and $6 the most events.
const activitySQL = `WITH events AS (
	SELECT 'publish_level' AS kind, s.first_published::timestamptz AS at, s.uploader AS actor,
	       'user' AS slot_type, s.id::bigint AS slot_id, NULL::uuid AS target, 0 AS count, 0::bigint AS score,
	       false AS republish, s.uploader AS level_owner
	FROM slots AS s WHERE s.published AND s.domain = $1 AND s.first_published IS NOT NULL
	UNION ALL
	SELECT 'publish_level', s.last_updated::timestamptz, s.uploader, 'user', s.id, NULL, 0, 0, true, s.uploader
	FROM slots AS s WHERE s.published AND s.domain = $1 AND s.last_updated > s.first_published
	UNION ALL
	SELECT 'mm_pick_level', s.team_picked_at, s.team_picked_by, 'user', s.id, NULL, 0, 0, false, s.uploader
	FROM slots AS s WHERE s.published AND s.domain = $1 AND s.team_picked_by IS NOT NULL
	UNION ALL
	SELECT 'heart_level', h.heart_time::timestamptz, h.owner, 'user', h.slot_id, NULL, 0, 0, false, s.uploader
	FROM hearts AS h JOIN slots AS s ON s.id = h.slot_id
	WHERE s.published AND s.domain = $1 AND h.heart_time IS NOT NULL
	UNION ALL
	SELECT 'dpad_rate_level', t.thumb_up_time::timestamptz, t.owner, 'user', t.slot_id, NULL, 0, 0, false, s.uploader
	FROM thumbs AS t JOIN slots AS s ON s.id = t.slot_id
	WHERE s.published AND s.domain = $1 AND t.thumb_up_time IS NOT NULL
	UNION ALL
	SELECT 'play_level', p.played_at, p.user_id, p.slot_type::text, p.slot_id, NULL, 1, 0, false, s.uploader
	FROM plays AS p LEFT JOIN slots AS s ON p.slot_type = 'user' AND s.id = p.slot_id
	WHERE p.domain = $1 AND (p.slot_type <> 'user' OR s.published)
	UNION ALL
	SELECT 'score', sc.achieved_time, sc.main_player, sc.slot_type::text, sc.slot_id, NULL, sc.type, sc.score,
	       false, s.uploader
	FROM scoreboard AS sc LEFT JOIN slots AS s ON sc.slot_type = 'user' AND s.id = sc.slot_id
	WHERE sc.domain = $1 AND (sc.slot_type <> 'user' OR s.published)
	UNION ALL
	SELECT 'heart_user', f.added_at::timestamptz, f.user_id, NULL, NULL, f.target_id, 0, 0, false, NULL
	FROM favourite_users AS f
)
SELECT e.kind, (EXTRACT(EPOCH FROM e.at) * 1000)::bigint, a.username, COALESCE(e.slot_type, ''),
       COALESCE(e.slot_id, 0), COALESCE(t.username, ''), e.count, e.score, e.republish
FROM events AS e JOIN users AS a ON a.id = e.actor LEFT JOIN users AS t ON t.id = e.target
WHERE e.at < $2 AND e.at >= $3
  AND NOT (a.username = ANY($4) OR COALESCE(t.username, '') = ANY($4))
  AND ($5::uuid IS NULL OR e.level_owner IS DISTINCT FROM $5)
ORDER BY e.at DESC LIMIT $6`

// GetActivity returns the events a query picks, newest first
func GetActivity(conn *pgxpool.Conn, q ActivityQuery) ([]ActivityEvent, error) {
	excluded := q.Excluded
	if excluded == nil {
		excluded = []string{} // ANY of NULL would leave out everything
	}
	var levelsOf any
	if q.ExcludeLevelsOf != uuid.Nil {
		levelsOf = q.ExcludeLevelsOf
	}
	rows, err := conn.Query(context.Background(), activitySQL, q.Domain, q.Before, q.Since, excluded, levelsOf, q.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []ActivityEvent{}
	for rows.Next() {
		var e ActivityEvent
		if err := rows.Scan(&e.Type, &e.Timestamp, &e.Actor, &e.SlotType, &e.SlotID, &e.Target, &e.Count, &e.Score, &e.Republish); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}
