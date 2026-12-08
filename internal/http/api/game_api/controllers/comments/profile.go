package comments

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// profileID looks up the profile a comment route names. A player the server doesn't know gives
// uuid.Nil and no error.
func profileID(r *http.Request, conn *pgxpool.Conn) (uuid.UUID, error) {
	id, err := db.UserIDByName(conn, r.PathValue("username"))
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	return id, err
}

// UserCommentsHandler answers userComments/{username}: the comments on a profile, newest first. A
// player the server doesn't know has none.
func UserCommentsHandler() http.HandlerFunc {
	return listHandler(func(r *http.Request, conn *pgxpool.Conn, viewer uuid.UUID, size, start uint64) ([]db.Comment, error) {
		profile, err := profileID(r, conn)
		if err != nil || profile == uuid.Nil {
			return nil, err
		}
		comments, _, err := db.GetProfileComments(conn, profile, viewer, size, start)
		return comments, err
	})
}

// PostUserCommentHandler answers postUserComment/{username}: a comment on a profile. Comments over
// db.CommentLimit are cut short, as Refresh does. Commenting on a player the server doesn't know
// changes nothing.
func PostUserCommentHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		message, ok := readComment(w, r)
		if !ok {
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		profile, err := profileID(r, conn)
		if err == nil && profile != uuid.Nil {
			err = db.PostProfileComment(conn, profile, session.UserID, message)
		}
		if err != nil {
			slog.Error("Failed to post comment", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to post comment")
		}
	}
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
		profile, err := profileID(r, conn)
		if err == nil {
			err = db.DeleteProfileComment(conn, profile, id, session.UserID)
		}
		answerDelete(w, err, session, id)
	}
}

// RateUserCommentHandler answers rateUserComment/{username}?commentId=&rating=
func RateUserCommentHandler() http.HandlerFunc {
	return rateHandler(db.RateProfileComment)
}
