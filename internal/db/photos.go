package db

import (
	"context"
	"errors"
	"fmt"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/common"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/photos"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"strconv"
)

const photoInsertSQL = `INSERT INTO photos (domain, author, small, medium, large, plan, slotType, slotField, timestamp) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id;`

func InsertPhoto(conn *pgxpool.Conn, photo *photos.UploadPhoto, author uuid.UUID, domain uint) (id uint64, err error) {

	tx, err := conn.Begin(context.Background())
	if err != nil {
		return
	}
	var slotField string

	switch photo.Slot.Type {
	case "user", "developer":
		slotField = strconv.FormatInt(photo.Slot.ID, 10)
	case "pod", "moon", "local":
		slotField = photo.Slot.RootLevel
	}

	row := tx.QueryRow(context.Background(), photoInsertSQL, domain, author, photo.Small, photo.Medium, photo.Large, photo.Plan, photo.Slot.Type, slotField, photo.Timestamp)
	err = row.Scan(&id)
	if err != nil {
		tx.Rollback(context.Background())
		return
	}

	for _, subject := range photo.Subjects.Subjects {
		userID := uuid.NullUUID{Valid: false}

		if subject.NpHandle.Username != "" { // Get the userid if it is a valid user, i.e. not a local one
			// the game is not currently required for photos
			user, err := GetUserByName(conn, subject.NpHandle.Username, common.LBP2)
			if err == nil {
				userID.Valid = true
				userID.UUID = user.ID
			}
		}

		x1, y1, x2, y2, err := photos.PhotoSubjectBounds(subject.Bounds).GetBounds()
		if err != nil {
			continue
		}

		_, err = tx.Exec(context.Background(), "INSERT INTO photo_subjects VALUES ($1,$2,$3,$4,$5,$6,$7);",
			id, userID, subject.DisplayName, x1, y1, x2, y2,
		)
		if err != nil {
			tx.Rollback(context.Background())
			return 0, err
		}
	}

	err = tx.Commit(context.Background())

	return
}

// The columns listPhotos reads, in its Scan order
const photoSelectSQL = `SELECT p.id, COALESCE(u.username, ''), p.small, p.medium, p.large, p.plan,
       p.slottype::text, COALESCE(p.slotfield, ''), p.timestamp
FROM photos p LEFT JOIN users u ON u.id = p.author`

// listPhotos returns a page of the photos that where matches, newest first, with their subjects.
// where's parameters are args; pageStart counts from 1, as the game's does.
func listPhotos(conn *pgxpool.Conn, where string, pageSize, pageStart uint64, args ...any) ([]photos.Photo, error) {
	offset := uint64(0)
	if pageStart > 1 {
		offset = pageStart - 1
	}
	query := fmt.Sprintf("%s WHERE %s ORDER BY p.id DESC LIMIT $%d OFFSET $%d",
		photoSelectSQL, where, len(args)+1, len(args)+2)
	rows, err := conn.Query(context.Background(), query, append(args, pageSize, offset)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []photos.Photo{}
	index := map[uint64]int{}
	for rows.Next() {
		var photo photos.Photo
		var slotField string
		if err := rows.Scan(&photo.ID, &photo.Author, &photo.Small, &photo.Medium, &photo.Large, &photo.Plan,
			&photo.Slot.Type, &slotField, &photo.Timestamp); err != nil {
			return nil, err
		}
		switch photo.Slot.Type {
		case "user", "developer":
			photo.Slot.ID, _ = strconv.ParseInt(slotField, 10, 64)
		default:
			photo.Slot.RootLevel = slotField
		}
		index[photo.ID] = len(out)
		out = append(out, photo)
	}
	if err := rows.Err(); err != nil || len(out) == 0 {
		return out, err
	}

	ids := make([]int64, 0, len(out))
	for id := range index {
		ids = append(ids, int64(id))
	}
	rows, err = conn.Query(context.Background(),
		`SELECT s.photo_id, COALESCE(u.username, ''), COALESCE(s.name, ''),
		        COALESCE(s.x1, 0), COALESCE(s.y1, 0), COALESCE(s.x2, 0), COALESCE(s.y2, 0)
		 FROM photo_subjects s LEFT JOIN users u ON u.id = s.user_id
		 WHERE s.photo_id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var photoID uint64
		var subject photos.PhotoSubject
		var x1, y1, x2, y2 float32
		if err := rows.Scan(&photoID, &subject.NpHandle.Username, &subject.DisplayName, &x1, &y1, &x2, &y2); err != nil {
			return nil, err
		}
		subject.Bounds = photos.FormatBounds(x1, y1, x2, y2)
		photo := &out[index[photoID]]
		photo.Subjects.Subjects = append(photo.Subjects.Subjects, subject)
	}
	return out, rows.Err()
}

// GetPhotosBy returns the photos a player took
func GetPhotosBy(conn *pgxpool.Conn, author uuid.UUID, domain uint, pageSize, pageStart uint64) ([]photos.Photo, error) {
	return listPhotos(conn, "p.author = $1 AND p.domain = $2", pageSize, pageStart, author, domain)
}

// GetPhotosWith returns the photos a player is in
func GetPhotosWith(conn *pgxpool.Conn, subject uuid.UUID, domain uint, pageSize, pageStart uint64) ([]photos.Photo, error) {
	return listPhotos(conn, "p.domain = $2 AND p.id IN (SELECT photo_id FROM photo_subjects WHERE user_id = $1)",
		pageSize, pageStart, subject, domain)
}

// GetSlotPhotosBy returns the photos a player took in a level: slotType is user or developer, and
// id its ID
func GetSlotPhotosBy(conn *pgxpool.Conn, slotType string, id uint64, author uuid.UUID, domain uint, pageSize, pageStart uint64) ([]photos.Photo, error) {
	return listPhotos(conn, "p.slottype = $1::slottype AND p.slotfield = $2 AND p.domain = $3 AND p.author = $4",
		pageSize, pageStart, slotType, strconv.FormatUint(id, 10), domain, author)
}

// GetSlotPhotos returns the photos taken in a level: slotType is user or developer, and id its ID
func GetSlotPhotos(conn *pgxpool.Conn, slotType string, id uint64, domain uint, pageSize, pageStart uint64) ([]photos.Photo, error) {
	return listPhotos(conn, "p.slottype = $1::slottype AND p.slotfield = $2 AND p.domain = $3",
		pageSize, pageStart, slotType, strconv.FormatUint(id, 10), domain)
}

// CountLevelPhotos counts the photos taken in a level
func CountLevelPhotos(conn *pgxpool.Conn, level LevelRef) (uint64, error) {
	var count uint64
	err := conn.QueryRow(context.Background(),
		"SELECT COUNT(1) FROM photos WHERE domain = $1 AND slottype = $2::slottype AND slotfield = $3",
		level.Domain, level.Type, strconv.FormatUint(level.ID, 10)).Scan(&count)
	return count, err
}

// ErrNotYourPhoto is a player deleting a photo someone else took
var ErrNotYourPhoto = errors.New("only a photo's author deletes it")

// DeletePhoto deletes a photo, for the player who took it only, as Refresh does. A photo that
// doesn't exist gives pgx.ErrNoRows. Its images stay, as other photos or levels may use them.
func DeletePhoto(conn *pgxpool.Conn, id int64, by uuid.UUID) error {
	ctx := context.Background()
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		var author *uuid.UUID
		if err := tx.QueryRow(ctx, "SELECT author FROM photos WHERE id = $1", id).Scan(&author); err != nil {
			return err
		}
		if author == nil || *author != by {
			return ErrNotYourPhoto
		}
		if _, err := tx.Exec(ctx, "DELETE FROM photo_subjects WHERE photo_id = $1", id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "DELETE FROM photos WHERE id = $1", id)
		return err
	})
}
