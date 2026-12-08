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

// The most friends myFriends lists: more than a PSN friends list holds
const maxFriends = 100

type FriendList struct {
	XMLName xml.Name        `xml:"myFriends"`
	Users   []*lbp_xml.User `xml:"user"`
}

// MyFriendsHandler answers myFriends: the profiles of the player's friends who play here, from
// the friends list the game sends to npdata
func MyFriendsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")

		friends, _, err := db.GetNpData(conn, session.UserID)
		if err != nil {
			slog.Error("Failed to get friends", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to get friends")
			return
		}

		list := FriendList{Users: []*lbp_xml.User{}}
		for _, name := range friends {
			if len(list.Users) == maxFriends {
				break
			}
			user, err := db.GetUserByName(conn, name, session.Game)
			if errors.Is(err, pgx.ErrNoRows) {
				continue // a friend who doesn't play here
			}
			if err != nil {
				slog.Error("Failed to get user", slog.String("username", name), slog.Any("error", err))
				utils.HttpLog(w, http.StatusInternalServerError, "Failed to get friends")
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
