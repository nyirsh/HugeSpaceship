package db

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Scoreboard names one of a level's scoreboards: type is the number of players (1 to 4). Asking
// for type 5, 6 or 7 gets the versus scoreboards, which are every type, from the last day, the
// last week, or all time, as Refresh reads them.
type Scoreboard struct {
	Domain   uint
	SlotType string // user or developer
	SlotID   uint64
	Type     int
}

// RankedScore is one player's best on a scoreboard
type RankedScore struct {
	MainPlayer string
	Players    []string
	Score      int64
	Rank       uint64
	Type       int
}

// ScoreboardPage is a page of a scoreboard, with how many scores it holds in all and the viewer's
// own best and rank (0 when they have none)
type ScoreboardPage struct {
	Scores    []RankedScore
	Total     uint64
	YourScore int64
	YourRank  uint64
}

// SubmitScore keeps a player's score on a scoreboard when it beats their best. players are the
// names of everyone who played, the uploader included.
func SubmitScore(conn *pgxpool.Conn, board Scoreboard, player uuid.UUID, players []string, score int64, platform string) error {
	_, err := conn.Exec(context.Background(),
		`INSERT INTO scoreboard (id, domain, slot_type, slot_id, type, main_player, players, score, achieved_time, platform)
		 VALUES (gen_random_uuid(), $1, $2::slottype, $3, $4, $5, $6, $7, now(), $8::platform)
		 ON CONFLICT (domain, slot_type, slot_id, type, main_player) DO UPDATE
		 SET score = EXCLUDED.score, players = EXCLUDED.players, achieved_time = EXCLUDED.achieved_time,
		     platform = EXCLUDED.platform
		 WHERE EXCLUDED.score > scoreboard.score`,
		board.Domain, board.SlotType, board.SlotID, board.Type, player, players, score, platform)
	return err
}

// rankedScoresSQL ranks a scoreboard's scores, best first and earliest first among equals:
// $1-$3 name the level, $4 is the type (0 for every type), $5 the earliest time a score counts
// from, and $6 the names to keep (NULL for everyone)
const rankedScoresSQL = `WITH board AS (
	SELECT sc.main_player, u.username, sc.players, sc.score, sc.type,
	       RANK() OVER (ORDER BY sc.score DESC) AS rank,
	       ROW_NUMBER() OVER (ORDER BY sc.score DESC, sc.achieved_time, sc.id) AS place
	FROM scoreboard AS sc JOIN users AS u ON u.id = sc.main_player
	WHERE sc.domain = $1 AND sc.slot_type = $2::slottype AND sc.slot_id = $3
	  AND ($4 = 0 OR sc.type = $4) AND sc.achieved_time >= $5
	  AND ($6::text[] IS NULL OR u.username = ANY($6))
) `

func (b Scoreboard) params(names []string) []any {
	scoreType, since := b.Type, time.Time{}
	switch b.Type {
	case 5:
		scoreType, since = 0, time.Now().AddDate(0, 0, -1)
	case 6:
		scoreType, since = 0, time.Now().AddDate(0, 0, -7)
	case 7:
		scoreType = 0
	}
	return []any{b.Domain, b.SlotType, b.SlotID, scoreType, since, names}
}

// GetScoreboard returns a page of a scoreboard for viewer: pageSize scores from pageStart (counting
// from 1), or, when aroundViewer is set and they have a score, from two places above theirs. names
// keeps only those players' scores; nil keeps everyone's.
func GetScoreboard(conn *pgxpool.Conn, board Scoreboard, viewer uuid.UUID, names []string, pageStart, pageSize uint64, aroundViewer bool) (ScoreboardPage, error) {
	ctx := context.Background()
	params := board.params(names)
	page := ScoreboardPage{Scores: []RankedScore{}}
	var yourPlace uint64
	err := conn.QueryRow(ctx, rankedScoresSQL+`SELECT COUNT(1),
		COALESCE(MAX(score) FILTER (WHERE main_player = $7), 0),
		COALESCE(MIN(rank) FILTER (WHERE main_player = $7), 0),
		COALESCE(MIN(place) FILTER (WHERE main_player = $7), 0) FROM board`,
		append(params, viewer)...).Scan(&page.Total, &page.YourScore, &page.YourRank, &yourPlace)
	if err != nil {
		return page, err
	}
	if aroundViewer && yourPlace > 0 {
		pageStart = max(yourPlace, 3) - 2
	}
	pageStart = max(pageStart, 1)

	rows, err := conn.Query(ctx, rankedScoresSQL+`SELECT username, players, score, rank, type FROM board
		WHERE place >= $7 ORDER BY place LIMIT $8`, append(params, pageStart, pageSize)...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		var score RankedScore
		if err := rows.Scan(&score.MainPlayer, &score.Players, &score.Score, &score.Rank, &score.Type); err != nil {
			return page, err
		}
		page.Scores = append(page.Scores, score)
	}
	return page, rows.Err()
}
