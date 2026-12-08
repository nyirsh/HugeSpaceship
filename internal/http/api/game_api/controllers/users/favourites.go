package users

import (
	"encoding/xml"
	"errors"
	"log/slog"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// userHeartHandler answers favourite/user/{username} or unfavourite/user/{username}. A player the
// server doesn't know changes nothing, and still gets a 200: the Vita crashes on a 404 here.
func userHeartHandler(change func(conn *pgxpool.Conn, owner uuid.UUID, username string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("username")
		if name == "" {
			utils.HttpLog(w, http.StatusBadRequest, "Missing user")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		if err := change(conn, session.UserID, name); err != nil {
			slog.Error("Failed to change hearted players", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to change hearted players")
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

// HeartUserHandler answers favourite/user/{username}
func HeartUserHandler() http.HandlerFunc { return userHeartHandler(db.HeartUser) }

// UnheartUserHandler answers unfavourite/user/{username}
func UnheartUserHandler() http.HandlerFunc { return userHeartHandler(db.UnheartUser) }

// HeartedUserList is a page of the players a player has hearted
type HeartedUserList struct {
	XMLName   xml.Name        `xml:"favouriteUsers"`
	Total     uint64          `xml:"total,attr"`
	HintStart uint64          `xml:"hint_start,attr"`
	Users     []*lbp_xml.User `xml:"user"`
}

// HeartedUsersHandler answers favouriteUsers/{username}: the players they've hearted, most recent
// first. A player the server doesn't know has hearted nobody.
func HeartedUsersHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start, size := lbp_xml.GetPage(r, 30, 100)
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		list := HeartedUserList{Users: []*lbp_xml.User{}}
		owner, err := db.UserIDByName(conn, r.PathValue("username"))
		switch {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			slog.Error("Failed to look up user", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to get users")
			return
		default:
			names, total, err := db.HeartedUsernames(conn, owner, size, start)
			if err != nil {
				slog.Error("Failed to get hearted players", slog.Any("error", err))
				utils.HttpLog(w, http.StatusInternalServerError, "Failed to get users")
				return
			}
			users, ok := usersByName(w, r, names)
			if !ok {
				return
			}
			list.Users, list.Total = users, total
			list.HintStart = min(start+size, total) // as the level lists do
		}
		if err := utils.XMLMarshal(w, &list); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}
