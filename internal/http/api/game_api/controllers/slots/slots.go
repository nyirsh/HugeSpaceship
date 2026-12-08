package slots

import (
	"fmt"
	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/db/query_builder"
	"github.com/HugeSpaceship/HugeSpaceship/internal/db/query_builder/query_types/slot_filter"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers/reviews"
	"github.com/HugeSpaceship/HugeSpaceship/internal/matching"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	slotModel "github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	httpUtils "github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

const invalidPaginationDataError = "Invalid pagination data"
const xmlMarshalError = "Failed to marshal xml"
const levelFetchError = "Failed to fetch levels"

func GetSlotsByHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}

		fmt.Println("Getting UserID for user " + r.URL.Query().Get("u"))

		userID, err := db.UserIDByName(conn, r.URL.Query().Get("u"))
		pageData, err := lbp_xml.GetPaginationData(r)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusBadRequest, invalidPaginationDataError)
			return
		}

		fmt.Println("Getting slots for user " + userID.String())

		slots, err := query_builder.RunQuery(conn, slot_filter.NewSlotsByFilter(userID), pageData)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusInternalServerError, levelFetchError)
			slog.Error("Failed to get levels", slog.Any("error", err))
			return
		}

		fmt.Println("marshalling levels for user " + userID.String())

		err = httpUtils.XMLMarshal(w, &slots)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusInternalServerError, xmlMarshalError)
			return
		}
	}
}

func GetSlotsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}

		query_builder.RenderQuery(conn, w, r, slot_filter.NewLatestFilter())
	}
}

func GetSlotHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}

		levelID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid level id")
			return
		}
		if levelID == 0 {
			httpUtils.HttpLog(w, http.StatusNotFound, "Invalid level")
			return
		}

		slot, err := db.GetSlot(conn, uint64(levelID))
		if err != nil {
			httpUtils.HttpLog(w, http.StatusNotFound, "Level not found")
			return
		}
		domain, _ := r.Context().Value("domain").(uint) // the game API's middleware always sets it
		slot.PlayerCount = uint64(matching.Rooms.PlayersInLevel(domain, matching.SlotOnline, int(slot.ID)))
		if session, ok := r.Context().Value("session").(auth.Session); ok {
			if err := db.SetSlotViewerFields(conn, &slot, session.UserID); err != nil {
				slog.Error("Failed to get the player's thumb and plays", slog.Any("error", err))
			}
			if review, err := db.GetYourReview(conn, slot.ID, session.UserID); err != nil {
				slog.Error("Failed to get the player's review", slog.Any("error", err))
			} else if review != nil {
				slot.YourReview = &slotModel.YourReview{Review: *reviews.NewReview(*review)}
			}
		}

		err = httpUtils.XMLMarshal(w, &slot)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusInternalServerError, xmlMarshalError)
			return
		}
	}
}

func LuckyDipHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}

		pageData, err := lbp_xml.GetPaginationData(r)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusBadRequest, invalidPaginationDataError)
			return
		}

		seed, err := strconv.ParseUint(r.URL.Query().Get("seed"), 10, 64)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid seed value")
			return
		}

		slots, err := query_builder.RunQuery(conn, slot_filter.NewLuckyDipFilter(seed), pageData)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusInternalServerError, levelFetchError)
			return
		}

		err = httpUtils.XMLMarshal(w, &slots)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusInternalServerError, xmlMarshalError)
			return
		}
	}
}

func HighestRatedLevelsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}

		pageData, err := lbp_xml.GetPaginationData(r)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusBadRequest, invalidPaginationDataError)
			return
		}

		slots, err := query_builder.RunQuery(conn, slot_filter.NewHighestRatedFilter(), pageData)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusBadRequest, levelFetchError)
			return
		}

		err = httpUtils.XMLMarshal(w, &slots)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusInternalServerError, xmlMarshalError)
			return
		}
	}
}

// The longest search the game's keyboard allows, with room to spare
const maxSearchLength = 100

// SearchSlotsHandler answers slots/search?query=: the levels whose name or description contains the
// query, newest first
func SearchSlotsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := strings.TrimSpace(r.URL.Query().Get("query"))
		if len(query) > maxSearchLength {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Search too long")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		query_builder.RenderQuery(conn, w, r, slot_filter.NewSearchFilter(query))
	}
}

// MostHeartedLevelsHandler answers slots/mostHearted: the levels with the most hearts first. The
// game's date, game and player filters aren't applied yet.
func MostHeartedLevelsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		query_builder.RenderQuery(conn, w, r, slot_filter.NewMostHeartedFilter())
	}
}

// MostUniquePlaysLevelsHandler answers slots/mostUniquePlays: the levels the most players have played
// first. The game's date, game and player filters aren't applied yet.
func MostUniquePlaysLevelsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		query_builder.RenderQuery(conn, w, r, slot_filter.NewMostUniquePlaysFilter())
	}
}

// BusiestLevelsHandler answers slots/busiest: the published levels players are in right now, the
// most players first
func BusiestLevelsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		domain, _ := r.Context().Value("domain").(uint) // the game API's middleware always sets it
		busiest := matching.Rooms.BusiestLevels(domain)
		ids := make([]int64, len(busiest))
		for i, level := range busiest {
			ids[i] = int64(level.LevelID)
		}
		query_builder.RenderQuery(conn, w, r, slot_filter.NewBusiestFilter(ids))
	}
}

// TeamPicksHandler answers slots/mmpicks: the levels an admin picked, the newest pick first
func TeamPicksHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		query_builder.RenderQuery(conn, w, r, slot_filter.NewTeamPicksFilter())
	}
}

// TaggedLevelsHandler answers slots/tag?tag=: the levels whose creator gave them that label, newest
// first. The Vita can't give levels player tags, so labels are what it has to search by.
func TaggedLevelsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		tag := r.URL.Query().Get("tag")
		slog.Debug("Levels by tag", slog.String("tag", tag))
		query_builder.RenderQuery(conn, w, r, slot_filter.NewLabelFilter(tag))
	}
}

// LikeLevelsHandler answers slots/like/{slotType}/{id}: levels that share labels with a published
// level, the most shared first. Refresh found the game writes this route's query with & instead of
// ?, as slots/like/user/276&pageStart=1&pageSize=30, so the page can come in the ID.
func LikeLevelsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idText, query, _ := strings.Cut(r.PathValue("id"), "&")
		if query != "" {
			if r.URL.RawQuery != "" {
				query += "&" + r.URL.RawQuery
			}
			r.URL.RawQuery = query
		}
		id, err := strconv.ParseUint(idText, 10, 64)
		if err != nil || id == 0 {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid level id")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		if r.PathValue("slotType") != "user" {
			id = 0 // the game's own levels have no labels: nothing is like them
		}
		query_builder.RenderQuery(conn, w, r, slot_filter.NewLikeFilter(id))
	}
}
