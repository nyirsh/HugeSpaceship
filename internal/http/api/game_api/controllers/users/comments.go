package users

import (
	"encoding/xml"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Comment is a comment as the game reads and posts them. Comments name their author without an
// icon.
type Comment struct {
	XMLName    xml.Name `xml:"comment"`
	ID         int64    `xml:"id"`
	Message    string   `xml:"message"`
	Timestamp  int64    `xml:"timestamp"` // Unix milliseconds
	NpHandle   string   `xml:"npHandle"`
	ThumbsUp   int64    `xml:"thumbsup"`
	ThumbsDown int64    `xml:"thumbsdown"`
	YourThumb  int64    `xml:"yourthumb"`
}

// CommentList is a page of comments
type CommentList struct {
	XMLName   xml.Name   `xml:"comments"`
	Total     uint64     `xml:"total,attr"`
	HintStart uint64     `xml:"hint_start,attr"`
	Comments  []*Comment `xml:"comment"`
}

// profileID looks up the profile a comment route names. A player the server doesn't know gives
// uuid.Nil and no error.
func profileID(w http.ResponseWriter, r *http.Request, conn *pgxpool.Conn) (uuid.UUID, bool) {
	id, err := db.UserIDByName(conn, r.PathValue("username"))
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, true
	}
	if err != nil {
		slog.Error("Failed to look up user", slog.Any("error", err))
		utils.HttpLog(w, http.StatusInternalServerError, "Failed to look up user")
		return uuid.Nil, false
	}
	return id, true
}

// UserCommentsHandler answers userComments/{username}: the comments on a profile, newest first. A
// player the server doesn't know has none.
func UserCommentsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start, size := lbp_xml.GetPage(r, 10, 100)
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		profile, ok := profileID(w, r, conn)
		if !ok {
			return
		}
		list := CommentList{Comments: []*Comment{}}
		if profile != uuid.Nil {
			comments, total, err := db.GetProfileComments(conn, profile, session.UserID, size, start)
			if err != nil {
				slog.Error("Failed to get comments", slog.Any("error", err))
				utils.HttpLog(w, http.StatusInternalServerError, "Failed to get comments")
				return
			}
			for _, c := range comments {
				list.Comments = append(list.Comments, &Comment{
					ID: c.ID, Message: c.Message, Timestamp: c.PostedMs, NpHandle: c.Author,
					ThumbsUp: c.ThumbsUp, ThumbsDown: c.ThumbsDown, YourThumb: c.YourThumb,
				})
			}
			list.Total = total
			list.HintStart = min(start+size, total) // as the level lists do
		}
		if err := utils.XMLMarshal(w, &list); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// PostUserCommentHandler answers postUserComment/{username}: a comment on a profile, sent as
// <comment><message>…</message></comment>. Comments over db.CommentLimit are cut short, as Refresh
// does. Commenting on a player the server doesn't know changes nothing.
func PostUserCommentHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
		if err != nil {
			utils.HttpLog(w, http.StatusBadRequest, "Failed to read the comment")
			return
		}
		var comment Comment
		if err := xml.Unmarshal(body, &comment); err != nil || comment.Message == "" {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid comment")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		profile, ok := profileID(w, r, conn)
		if !ok || profile == uuid.Nil {
			return
		}
		if err := db.PostProfileComment(conn, profile, session.UserID, comment.Message); err != nil {
			slog.Error("Failed to post comment", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to post comment")
		}
	}
}

// commentID reads the commentId a delete or rating names
func commentID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.URL.Query().Get("commentId"), 10, 64)
	return id, err == nil && id > 0
}

// DeleteUserCommentHandler answers deleteUserComment/{username}?commentId=: its author, or the
// profile's owner, deletes a comment
func DeleteUserCommentHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := commentID(r)
		if !ok {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid comment id")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		profile, ok := profileID(w, r, conn)
		if !ok {
			return
		}
		err = db.DeleteProfileComment(conn, profile, id, session.UserID)
		switch {
		case err == nil:
		case errors.Is(err, pgx.ErrNoRows):
			utils.HttpLog(w, http.StatusBadRequest, "No such comment")
		case errors.Is(err, db.ErrNotYourComment):
			slog.Warn("Player tried to delete someone else's comment", slog.String("user", session.Username), slog.Int64("comment", id))
			utils.HttpLog(w, http.StatusUnauthorized, "Not your comment")
		default:
			slog.Error("Failed to delete comment", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to delete comment")
		}
	}
}

// RateUserCommentHandler answers rateUserComment/{username}?commentId=&rating=: a thumb up (1),
// down (-1), or taken back (0)
func RateUserCommentHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := commentID(r)
		rating, err := strconv.Atoi(r.URL.Query().Get("rating"))
		if !ok || err != nil || rating < -1 || rating > 1 {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid rating")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		err = db.RateProfileComment(conn, id, session.UserID, rating)
		switch {
		case err == nil:
		case errors.Is(err, pgx.ErrNoRows):
			utils.HttpLog(w, http.StatusNotFound, "No such comment")
		default:
			slog.Error("Failed to rate comment", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to rate comment")
		}
	}
}
