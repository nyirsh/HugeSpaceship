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

// The most players one users request looks up: the game asks for a handful at a time
const maxUsersPerRequest = 50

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

// UsersGetHandler answers users?u=a&u=b, with the players it knows of those named, and nothing for
// the others
func UsersGetHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")

		list := UserList{Users: []*lbp_xml.User{}}
		for _, name := range requestedUsernames(r) {
			user, err := db.GetUserByName(conn, name, session.Game)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				slog.Error("Failed to get user", slog.String("username", name), slog.Any("error", err))
				utils.HttpLog(w, http.StatusInternalServerError, "Failed to get users")
				return
			}
			user.Game = strconv.Itoa(session.Game.ToInt())
			list.Users = append(list.Users, user)
		}

		if err := utils.XMLMarshal(w, &list); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}
