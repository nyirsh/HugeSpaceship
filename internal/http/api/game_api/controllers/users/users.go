package users

import (
	"encoding/xml"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/jackc/pgx/v5"
)

// The most players one users or userList request looks up: userList sends the whole PSN friends
// list, which holds up to 100
const maxUsersPerRequest = 100

type UserList struct {
	XMLName xml.Name        `xml:"users"`
	Users   []*lbp_xml.User `xml:"user"`
}

// requestedUsernames is the u parameters of a users request, without empty or repeated ones, and
// no more than maxUsersPerRequest of them
func requestedUsernames(r *http.Request) []string {
	seen := map[string]bool{}
	var names []string
	for _, name := range r.URL.Query()["u"] {
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
		if len(names) == maxUsersPerRequest {
			break
		}
	}
	return names
}

// PaginatedUserList is userList's answer: the game reads it as a page of a list, with the list's
// total and where the next page starts, like the level lists
type PaginatedUserList struct {
	XMLName   xml.Name        `xml:"users"`
	Total     int             `xml:"total,attr"`
	HintStart int             `xml:"hint_start,attr"`
	Users     []*lbp_xml.User `xml:"user"`
}

// newPaginatedUserList is all the found players as one page: there's no next one
func newPaginatedUserList(users []*lbp_xml.User) PaginatedUserList {
	return PaginatedUserList{Total: len(users), HintStart: len(users), Users: users}
}

// lookUpUsers finds the players named in the request's u parameters, skipping those who don't play
// here. It answers the request itself when that fails, and returns false.
func lookUpUsers(w http.ResponseWriter, r *http.Request) ([]*lbp_xml.User, bool) {
	return usersByName(w, r, requestedUsernames(r))
}

// usersByName finds the named players, skipping those who don't play here. It answers the request
// itself when that fails, and returns false.
func usersByName(w http.ResponseWriter, r *http.Request, names []string) ([]*lbp_xml.User, bool) {
	conn, err := db.GetRequestConnection(r)
	if err != nil {
		panic(err)
	}
	session := utils.GetContextValue[auth.Session](r.Context(), "session")

	users := []*lbp_xml.User{}
	for _, name := range names {
		user, err := db.GetUserByName(conn, name, session.Game)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			slog.Error("Failed to get user", slog.String("username", name), slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to get users")
			return nil, false
		}
		user.Game = strconv.Itoa(session.Game.ToInt())
		users = append(users, user)
	}
	return users, true
}

// UsersGetHandler answers users?u=a&u=b, with the players it knows of those named, and nothing for
// the others
func UsersGetHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users, ok := lookUpUsers(w, r)
		if !ok {
			return
		}
		if err := utils.XMLMarshal(w, &UserList{Users: users}); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// UserListGetHandler answers userList?u=a&u=b, the Vita's lookup of its PSN friends: the players it
// knows of those named, as a page of a list. Neither Refresh nor Lighthouse has this route; the
// attributes are those the game's code names next to it (total, hint_start).
func UserListGetHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users, ok := lookUpUsers(w, r)
		if !ok {
			return
		}
		list := newPaginatedUserList(users)
		if err := utils.XMLMarshal(w, &list); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}
