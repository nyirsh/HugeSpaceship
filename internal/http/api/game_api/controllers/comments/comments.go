// Package comments answers the game's comment routes, for comments on profiles and on levels
package comments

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

// CommentList is a page of comments. It has no total or hint_start, as Refresh's and Lighthouse's
// don't: the game reads only the comments.
type CommentList struct {
	XMLName  xml.Name   `xml:"comments"`
	Comments []*Comment `xml:"comment"`
}

func newCommentList(comments []db.Comment) CommentList {
	list := CommentList{Comments: []*Comment{}}
	for _, c := range comments {
		list.Comments = append(list.Comments, &Comment{
			ID: c.ID, Message: c.Message, Timestamp: c.PostedMs, NpHandle: c.Author,
			ThumbsUp: c.ThumbsUp, ThumbsDown: c.ThumbsDown, YourThumb: c.YourThumb,
		})
	}
	return list
}

// listHandler answers a list of comments: get fetches a page of them for the viewer, or reports
// that there's no profile or level to have any
func listHandler(get func(r *http.Request, conn *pgxpool.Conn, viewer uuid.UUID, size, start uint64) ([]db.Comment, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start, size := lbp_xml.GetPage(r, 10, 100)
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		comments, err := get(r, conn, session.UserID, size, start)
		if err != nil {
			slog.Error("Failed to get comments", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to get comments")
			return
		}
		list := newCommentList(comments)
		if err := utils.XMLMarshal(w, &list); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// readComment reads a posted comment, <comment><message>…</message></comment>
func readComment(w http.ResponseWriter, r *http.Request) (string, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	if err != nil {
		utils.HttpLog(w, http.StatusBadRequest, "Failed to read the comment")
		return "", false
	}
	var comment Comment
	if err := xml.Unmarshal(body, &comment); err != nil || comment.Message == "" {
		utils.HttpLog(w, http.StatusBadRequest, "Invalid comment")
		return "", false
	}
	return comment.Message, true
}

// commentID reads the commentId a delete or rating names
func commentID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.URL.Query().Get("commentId"), 10, 64)
	return id, err == nil && id > 0
}

// answerDelete answers a delete from what the database said
func answerDelete(w http.ResponseWriter, err error, session auth.Session, id int64) {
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

// rateHandler answers a rating: ?commentId=&rating=, a thumb up (1), down (-1), or taken back (0)
func rateHandler(rate func(conn *pgxpool.Conn, commentID int64, user uuid.UUID, rating int) error) http.HandlerFunc {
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
		err = rate(conn, id, session.UserID, rating)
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
