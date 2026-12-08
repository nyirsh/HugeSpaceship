package slots

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	ra "github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/recent_activity"
	httpUtils "github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/jackc/pgx/v5"
)

const (
	// The most events a page of recent activity holds, as Refresh limits it
	maxActivityEvents = 100
	// How far back a page goes when the game doesn't say, as Refresh does
	defaultActivityWindow = 7 * 24 * time.Hour
)

// groupActivity lays out events (newest first) as the game shows them, as Refresh does: a group per
// level, or per hearted player for heart_user, holding a subgroup per player who did something
// there. A group's timestamp is its newest event's.
func groupActivity(events []db.ActivityEvent) []*ra.Group {
	roots := []*ra.Group{}
	byRoot := map[string]*ra.Group{}
	byChild := map[string]*ra.Group{}
	for _, e := range events {
		event := ra.Event{Type: e.Type, Timestamp: e.Timestamp, Actor: e.Actor}
		var rootKey string
		var root *ra.Group
		if e.Type == "heart_user" {
			event.User = e.Target
			rootKey = "user\x00" + e.Target
			root = &ra.Group{Type: "user", UserID: e.Target}
		} else {
			slot := &ra.SlotID{Type: e.SlotType, ID: e.SlotID}
			event.Slot = slot
			rootKey = "level\x00" + e.SlotType + "\x00" + strconv.FormatUint(e.SlotID, 10)
			root = &ra.Group{Type: "level", SlotID: slot}
		}
		switch e.Type {
		case "play_level":
			event.Count = e.Count
		case "score":
			score := e.Score
			event.Count, event.Score = e.Count, &score
		case "publish_level":
			republish := e.Republish
			event.Republish = &republish
		}

		if existing, ok := byRoot[rootKey]; ok {
			root = existing
		} else {
			root.Timestamp = e.Timestamp
			root.Subgroups = &ra.Groups{}
			byRoot[rootKey] = root
			roots = append(roots, root)
		}
		childKey := rootKey + "\x00" + e.Actor
		child, ok := byChild[childKey]
		if !ok {
			child = &ra.Group{Type: "user", UserID: e.Actor, Timestamp: e.Timestamp, Events: &ra.Events{}}
			byChild[childKey] = child
			root.Subgroups.Groups = append(root.Subgroups.Groups, child)
		}
		child.Events.Events = append(child.Events.Events, event)
	}
	return roots
}

// queryMillis reads a time in milliseconds from the query, or returns fallback when it's missing
func queryMillis(r *http.Request, name string, fallback time.Time) (time.Time, bool) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return fallback, true
	}
	ms, err := strconv.ParseInt(value, 10, 64)
	return time.UnixMilli(ms), err == nil
}

// StreamHandler answers stream, the recent activity: levels published, hearted, rated, played
// and scored on, and players hearted, from before timestamp back to endTimestamp (a week by default).
// excludeMyself, excludeFriends, excludeFavouriteUsers and excludeMyLevels leave those out. The
// server has no news, so excludeNews changes nothing.
func StreamHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		before, ok := queryMillis(r, "timestamp", time.Now())
		since, sinceOK := queryMillis(r, "endTimestamp", before.Add(-defaultActivityWindow))
		if !ok || !sinceOK {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid timestamp")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := httpUtils.GetContextValue[auth.Session](r.Context(), "session")
		query := db.ActivityQuery{
			Domain: httpUtils.GetContextValue[uint](r.Context(), "domain"),
			Before: before, Since: since, Limit: maxActivityEvents,
		}
		flag := func(name string) bool { return r.URL.Query().Get(name) == "true" }
		if flag("excludeMyself") {
			query.Excluded = append(query.Excluded, session.Username)
		}
		if flag("excludeFriends") {
			friends, _, err := db.GetNpData(conn, session.UserID)
			if err != nil {
				slog.Error("Failed to get friends", slog.Any("error", err))
			}
			query.Excluded = append(query.Excluded, friends...)
		}
		if flag("excludeFavouriteUsers") {
			hearted, _, err := db.HeartedUsernames(conn, session.UserID, 1000, 1)
			if err != nil {
				slog.Error("Failed to get hearted players", slog.Any("error", err))
			}
			query.Excluded = append(query.Excluded, hearted...)
		}
		if flag("excludeMyLevels") {
			query.ExcludeLevelsOf = session.UserID
		}

		events, err := db.GetActivity(conn, query)
		if err != nil {
			slog.Error("Failed to get recent activity", slog.Any("error", err))
			httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to get recent activity")
			return
		}

		// The next page starts where this one ends: the window's start, or the oldest event when the
		// page is full
		end := since.UnixMilli()
		if len(events) == maxActivityEvents {
			end = events[len(events)-1].Timestamp
		}
		stream := ra.Stream{
			StartTimestamp: before.UnixMilli(),
			EndTimestamp:   end,
			Groups:         ra.Groups{Groups: groupActivity(events)},
			Users:          ra.Users{Users: []*lbp_xml.User{}},
			Slots:          ra.Slots{Slots: []any{}},
		}

		// The players and levels the events name
		seenUsers, seenSlots := map[string]bool{}, map[ra.SlotID]bool{}
		for _, e := range events {
			for _, name := range []string{e.Actor, e.Target} {
				if name == "" || seenUsers[name] {
					continue
				}
				seenUsers[name] = true
				user, err := db.GetUserByName(conn, name, session.Game)
				if err != nil {
					if !errors.Is(err, pgx.ErrNoRows) {
						slog.Error("Failed to get user", slog.Any("error", err))
					}
					continue
				}
				user.Game = strconv.Itoa(session.Game.ToInt())
				stream.Users.Users = append(stream.Users.Users, user)
			}
			id := ra.SlotID{Type: e.SlotType, ID: e.SlotID}
			if e.SlotType == "" || seenSlots[id] {
				continue
			}
			seenSlots[id] = true
			if e.SlotType == "developer" {
				stream.Slots.Slots = append(stream.Slots.Slots, newDeveloperSlot(e.SlotID))
				continue
			}
			level, err := db.GetSlot(conn, e.SlotID)
			if err != nil {
				if !errors.Is(err, pgx.ErrNoRows) {
					slog.Error("Failed to get level", slog.Any("error", err))
				}
				continue
			}
			stream.Slots.Slots = append(stream.Slots.Slots, level)
		}

		if err := httpUtils.XMLMarshal(w, &stream); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// PlayerStreamHandler answers stream/user2/{username}, a player's own activity on their profile,
// with nothing (204), as Refresh does: Refresh found the game rejects a real page there and asks
// again and again.
func PlayerStreamHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}
}
