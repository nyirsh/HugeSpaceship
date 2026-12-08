package db

import (
	"context"
	"errors"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/common"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

const insertSQL = `INSERT INTO slots (
                   name, description, 
                   icon, root_level, location_x, location_y, 
                   initially_locked, sub_level, lbp1only, 
                   shareable, background, level_type, 
                   min_players, max_players, move_required, domain, uploader, first_published, last_updated, game, published)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,true) RETURNING id;`

// setAuthorLabels stores the labels a level's creator picked, from its authorLabels
func setAuthorLabels(tx pgx.Tx, id uint64, authorLabels string) error {
	_, err := tx.Exec(context.Background(), "UPDATE slots SET author_labels = $2 WHERE id = $1",
		id, slot.ParseLabels(authorLabels))
	return err
}

func InsertSlot(conn *pgxpool.Conn, slot *slot.Upload, uploader uuid.UUID, game uint, domain uint) (uint64, error) {
	tx, err := conn.Begin(context.Background())
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.Background())

	var id uint64
	err = tx.QueryRow(context.Background(), insertSQL, slot.Name, slot.Description, slot.Icon, slot.RootLevel, slot.Location.X, slot.Location.Y,
		slot.InitiallyLocked, slot.IsSubLevel, slot.IsLBP1Only, slot.Shareable,
		slot.Background, slot.LevelType, slot.MinPlayers, slot.MaxPlayers, slot.MoveRequired, domain, uploader, time.Now(), time.Now(), game,
	).Scan(&id)
	if err != nil {
		return 0, err
	}

	if err := setAuthorLabels(tx, id, slot.AuthorLabels); err != nil {
		return 0, err
	}

	for _, res := range slot.Resources {
		_, err := tx.Exec(context.Background(), "INSERT INTO slot_resources VALUES($1, $2)", id, res)
		if err != nil {
			return 0, err
		}
	}

	err = tx.Commit(context.Background())
	if err != nil {
		return 0, err
	}
	return id, err
}

const getSlotXML = `
SELECT 
  s.id, s.uploader, s.location_x, s.location_y, s.name, s.description, s.root_level, --FIXME: Add game to db schema
  s.icon, s.initially_locked, s.sub_level, s.lbp1only, s.background, s.shareable, s.min_players, s.max_players,
  s.first_published, s.last_updated, s.game, array_to_string(s.author_labels, ',') AS author_labels,
  s.team_picked_at IS NOT NULL AS mmpick,
 
  COUNT(DISTINCT h.owner) AS heart_count,
  COUNT(DISTINCT tu.owner ) AS thumbs_up_count,
  COUNT(DISTINCT td.owner ) AS thumbs_down_count,
  (SELECT COUNT(1) FROM plays AS p WHERE p.slot_type = 'user' AND p.slot_id = s.id) AS total_play_count,
  (SELECT COUNT(DISTINCT p.user_id) FROM plays AS p WHERE p.slot_type = 'user' AND p.slot_id = s.id) AS play_count,
  (SELECT COUNT(DISTINCT sc.main_player) FROM scoreboard AS sc
   WHERE sc.slot_type = 'user' AND sc.slot_id = s.id) AS completion_count,
  (SELECT COUNT(1) FROM level_comments AS lc
   WHERE lc.domain = s.domain AND lc.slot_type = 'user' AND lc.slot_id = s.id) AS comment_count,
  (SELECT COUNT(1) FROM reviews AS rv WHERE rv.slot_id = s.id) AS review_count,
  (SELECT COUNT(1) FROM photos AS ph WHERE ph.domain = s.domain AND ph.slottype = 'user' AND ph.slotfield = s.id::text) AS photo_count,
  (SELECT COUNT(1) FROM photos AS ph WHERE ph.domain = s.domain AND ph.slottype = 'user' AND ph.slotfield = s.id::text
   AND ph.author = s.uploader) AS author_photo_count
FROM 
  slots AS s
LEFT JOIN 
  hearts AS h ON s.id = h.slot_id 
LEFT JOIN 
  thumbs AS tu ON s.id = tu.slot_id AND NOT tu.down
LEFT JOIN
  thumbs AS td ON s.id = td.slot_id AND td.down
WHERE 
  (s.id = $1) AND s.published
GROUP BY
  s.id;`

func GetSlot(conn *pgxpool.Conn, id uint64) (slot.Slot, error) {

	rows, err := conn.Query(context.Background(), getSlotXML, id)
	if err != nil {
		return slot.Slot{}, err
	}
	dbSlot, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[slot.Slot])
	if err != nil {
		return slot.Slot{}, err
	}

	dbSlot.NpHandle, err = NpHandleByUserID(conn, dbSlot.UploaderID)
	if err != nil {
		return slot.Slot{}, err
	}

	dbSlot.FirstPublishedXML = strconv.FormatInt(dbSlot.FirstPublished.UnixMilli(), 10)
	dbSlot.LastUpdatedXML = strconv.FormatInt(dbSlot.LastUpdated.UnixMilli(), 10)
	dbSlot.Type = "user"
	dbSlot.Game = 1
	dbSlot.Lbp2PlayCount = dbSlot.PlayCount
	dbSlot.Lbp2CompletionCount = dbSlot.CompletionCount
	dbSlot.Location = common.Location{
		X: dbSlot.LocationX,
		Y: dbSlot.LocationY,
	}
	dbSlot.PublishedIn = common.GameType(strings.ToLower(string(common.LBP2)))
	dbSlot.Icon = strings.TrimSpace(dbSlot.Icon)
	// Left false, the game says the level's creator disabled them
	dbSlot.CommentsEnabled = slot.LevelFeatures.Comments
	dbSlot.ReviewsEnabled = slot.LevelFeatures.Reviews
	dbSlot.Labels = dbSlot.AuthorLabels

	return dbSlot, nil
}

func GetTotalSlots(conn pgx.Tx) (uint64, error) {
	row := conn.QueryRow(context.Background(), "SELECT COUNT(1) FROM slots;")
	var total uint64
	return total, row.Scan(&total)
}

func GetTotalSlotsByDomain(conn pgx.Tx, domain uint) (uint64, error) {
	row := conn.QueryRow(context.Background(), "SELECT COUNT(1) FROM slots WHERE domain = $1;", domain)
	var total uint64
	return total, row.Scan(&total)
}

func GetLevelOwner(conn *pgxpool.Conn, id uint64) (uploader uuid.UUID, err error) {
	row := conn.QueryRow(context.Background(), "SELECT uploader FROM slots WHERE id = $1;", id)

	err = row.Scan(&uploader)
	return
}

func DeleteSlot(conn *pgxpool.Conn, id uint64) (err error) {
	_, err = conn.Exec(context.Background(), "UPDATE slots SET published = false WHERE id = $1;", id)
	return
}

const updateSQL = `UPDATE slots SET name = $2, description = $3, 
                   icon = $4, root_level = $5, location_x = $6, location_y = $7, 
                   initially_locked = $8, sub_level = $9, lbp1only = $10, 
                   shareable = $11, background = $12, level_type = $13, 
                   min_players = $14, max_players = $15, move_required = $16, last_updated = $17, published = true
				WHERE id = $1;
`

func UpdateSlot(conn *pgxpool.Conn, slot *slot.Upload) error {

	tx, err := conn.Begin(context.Background())
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(context.Background(), updateSQL, slot.ID, slot.Name, slot.Description, slot.Icon, slot.RootLevel, slot.Location.X, slot.Location.Y,
		slot.InitiallyLocked, slot.IsSubLevel, slot.IsLBP1Only, slot.Shareable,
		slot.Background, slot.LevelType, slot.MinPlayers, slot.MaxPlayers, slot.MoveRequired, time.Now(),
	)
	if err != nil {
		return err
	}

	if err := setAuthorLabels(tx, slot.ID, slot.AuthorLabels); err != nil {
		return err
	}

	for _, res := range slot.Resources {
		_, err := tx.Exec(context.Background(), "INSERT INTO slot_resources VALUES($1, $2)", slot.ID, res)
		if err != nil {
			slog.Debug("Failed to insert slot resource", "resource", res, "error", err)
		}
	}

	err = tx.Commit(context.Background())
	if err != nil {
		return err
	}
	return err
}

// CountPublishedSlots counts the levels published on a platform domain (0 PS3, 1 Vita, 2 PSP)
func CountPublishedSlots(conn *pgxpool.Conn, domain uint) (uint64, error) {
	var total uint64
	err := conn.QueryRow(context.Background(),
		"SELECT COUNT(1) FROM slots WHERE domain = $1 AND published", domain).Scan(&total)
	return total, err
}

// SetThumb records a player's rating of a level: 1 thumbs up, -1 thumbs down, 0 neither. It
// replaces the player's earlier rating of it.
func SetThumb(conn *pgxpool.Conn, slotID uint64, owner uuid.UUID, rating int) error {
	ctx := context.Background()
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "DELETE FROM thumbs WHERE slot_id = $1 AND owner = $2", slotID, owner); err != nil {
			return err
		}
		if rating == 0 {
			return nil
		}
		_, err := tx.Exec(ctx, "INSERT INTO thumbs (slot_id, owner, thumb_up_time, down) VALUES ($1, $2, now(), $3)",
			slotID, owner, rating < 0)
		return err
	})
}

// viewerSlotFieldsSQL is, for player $1, their thumb (-1, 0 or 1) and play count on each of the
// levels $2
const viewerSlotFieldsSQL = `SELECT s.id::bigint,
	COALESCE((SELECT CASE WHEN t.down THEN -1 ELSE 1 END FROM thumbs AS t
	          WHERE t.slot_id = s.id AND t.owner = $1 LIMIT 1), 0),
	(SELECT COUNT(1) FROM plays AS p WHERE p.slot_type = 'user' AND p.slot_id = s.id AND p.user_id = $1)
FROM slots AS s WHERE s.id = ANY($2)`

// SetSlotViewerFields fills in, for the player viewing a level, their thumb on it (yourDPadRating)
// and how many times they've played it (yourlbp2PlayCount)
func SetSlotViewerFields(conn *pgxpool.Conn, level *slot.Slot, viewer uuid.UUID) error {
	if viewer == uuid.Nil {
		return nil
	}
	var id int64
	err := conn.QueryRow(context.Background(), viewerSlotFieldsSQL, viewer, []int64{int64(level.ID)}).
		Scan(&id, &level.YourDPadRating, &level.YourLBP2PlayCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}

// SetViewerSlotFields fills in, for the player viewing a list of levels, their thumb on each
// (yourDPadRating) and how many times they've played it (yourlbp2PlayCount)
func SetViewerSlotFields(tx pgx.Tx, slots []slot.SearchSlot, viewer uuid.UUID) error {
	if viewer == uuid.Nil || len(slots) == 0 {
		return nil
	}
	index := map[int64]int{}
	ids := make([]int64, 0, len(slots))
	for i, s := range slots {
		id, err := strconv.ParseInt(s.ID, 10, 64)
		if err != nil {
			continue
		}
		index[id] = i
		ids = append(ids, id)
	}
	rows, err := tx.Query(context.Background(), viewerSlotFieldsSQL, viewer, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var rating int
		var plays uint64
		if err := rows.Scan(&id, &rating, &plays); err != nil {
			return err
		}
		slots[index[id]].YourDPadRating = rating
		slots[index[id]].YourLbp2PlayCount = plays
	}
	return rows.Err()
}

// RecordPlay counts a player starting a level. A user level that doesn't exist isn't counted.
func RecordPlay(conn *pgxpool.Conn, domain uint, slotType string, slotID uint64, player uuid.UUID) error {
	_, err := conn.Exec(context.Background(),
		`INSERT INTO plays (domain, slot_type, slot_id, user_id)
		 SELECT $1, $2::slottype, $3, $4
		 WHERE $2 <> 'user' OR EXISTS (SELECT 1 FROM slots WHERE id = $3)`, domain, slotType, slotID, player)
	return err
}
