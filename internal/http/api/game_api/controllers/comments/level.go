package comments

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// levelRef reads the level a comment route names, {slotType}/{id}: a user level (one players
// published) or a developer level (the game's own)
func levelRef(r *http.Request) (db.LevelRef, bool) {
	slotType := r.PathValue("slotType")
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 || (slotType != "user" && slotType != "developer") {
		return db.LevelRef{}, false
	}
	domain, _ := r.Context().Value("domain").(uint) // the game API's middleware always sets it
	return db.LevelRef{Domain: domain, Type: slotType, ID: id}, true
}

// LevelCommentsHandler answers comments/{slotType}/{id}: the comments on a level, newest first
func LevelCommentsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		level, ok := levelRef(r)
		if !ok {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid level")
			return
		}
		listHandler(func(r *http.Request, conn *pgxpool.Conn, viewer uuid.UUID, size, start uint64) ([]db.Comment, error) {
			comments, _, err := db.GetLevelComments(conn, level, viewer, size, start)
			return comments, err
		})(w, r)
	}
}

// PostLevelCommentHandler answers postComment/{slotType}/{id}: a comment on a level, refused (403)
// when the config turns level comments off. Comments over db.CommentLimit are cut short, as Refresh
// does. Commenting on a user level that isn't published
// changes nothing.
func PostLevelCommentHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !slot.LevelFeatures.Comments {
			utils.HttpLog(w, http.StatusForbidden, "Level comments are disabled")
			return
		}
		level, ok := levelRef(r)
		if !ok {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid level")
			return
		}
		message, ok := readComment(w, r)
		if !ok {
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		if _, err := db.PostLevelComment(conn, level, session.UserID, message); err != nil {
			slog.Error("Failed to post comment", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to post comment")
		}
	}
}

// DeleteLevelCommentHandler answers deleteComment/{slotType}/{id}?commentId=: its author, or the
// level's publisher, deletes a comment
func DeleteLevelCommentHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		level, ok := levelRef(r)
		id, idOK := commentID(r)
		if !ok || !idOK {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid comment")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		answerDelete(w, db.DeleteLevelComment(conn, level, id, session.UserID), session, id)
	}
}

// RateLevelCommentHandler answers rateComment/{slotType}/{id}?commentId=&rating=
func RateLevelCommentHandler() http.HandlerFunc {
	return rateHandler(db.RateLevelComment)
}
