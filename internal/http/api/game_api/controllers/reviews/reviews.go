// Package reviews answers the game's review routes: players' reviews of published levels, and the
// thumbs other players give them. It follows Refresh, and Lighthouse for deleting.
package reviews

import (
	"encoding/xml"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/jackc/pgx/v5"
)

// ReviewList is a page of reviews
type ReviewList struct {
	XMLName   xml.Name       `xml:"reviews"`
	HintStart uint64         `xml:"hint_start,attr"`
	Reviews   []*slot.Review `xml:"review"`
}

// NewReview makes a review as the game reads it
func NewReview(r db.Review) *slot.Review {
	review := &slot.Review{
		ID: r.ID, Slot: slot.ReviewSlot{Type: "user", ID: r.LevelID}, Reviewer: r.Reviewer,
		Timestamp: r.PostedMs, Labels: strings.Join(r.Labels, ","), DeletedBy: "none", Text: r.Message,
		Thumb: r.Thumb, ThumbsUp: r.ThumbsUp, ThumbsDown: r.ThumbsDown, YourThumb: r.YourThumb,
	}
	if r.DeletedBy != nil {
		review.Deleted, review.DeletedBy = true, *r.DeletedBy
	}
	return review
}

func newReviewList(reviews []db.Review, start uint64) ReviewList {
	list := ReviewList{HintStart: start + uint64(len(reviews)), Reviews: []*slot.Review{}}
	for _, r := range reviews {
		list.Reviews = append(list.Reviews, NewReview(r))
	}
	return list
}

func sendList(w http.ResponseWriter, list ReviewList) {
	if err := utils.XMLMarshal(w, &list); err != nil {
		slog.Error("Failed to send response", slog.Any("error", err))
	}
}

// userLevelID reads the level a review route names, user/{id}. Only levels players published have
// reviews: the game's own levels aren't in slots.
func userLevelID(r *http.Request) (uint64, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0 && r.PathValue("slotType") == "user"
}

// ReviewsForHandler answers reviewsFor/{slotType}/{id}: a level's reviews, newest first. A level
// that has none, or isn't there, gets an empty list, as the Vita may fail on a 404.
func ReviewsForHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start, size := lbp_xml.GetPage(r, 10, 100)
		id, ok := userLevelID(r)
		if !ok {
			sendList(w, newReviewList(nil, start))
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		reviews, err := db.GetLevelReviews(conn, id, session.UserID, size, start)
		if err != nil {
			slog.Error("Failed to get reviews", slog.Uint64("level", id), slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to get reviews")
			return
		}
		sendList(w, newReviewList(reviews, start))
	}
}

// ReviewsByHandler answers reviewsBy/{username}: the reviews a player wrote, newest first. A player
// who isn't there gets an empty list.
func ReviewsByHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start, size := lbp_xml.GetPage(r, 10, 100)
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		reviewer, err := db.UserIDByName(conn, r.PathValue("username"))
		if errors.Is(err, pgx.ErrNoRows) {
			sendList(w, newReviewList(nil, start))
			return
		} else if err != nil {
			slog.Error("Failed to get player", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to get reviews")
			return
		}
		domain, _ := r.Context().Value("domain").(uint) // the game API's middleware always sets it
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		reviews, err := db.GetUserReviews(conn, domain, reviewer, session.UserID, size, start)
		if err != nil {
			slog.Error("Failed to get reviews", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to get reviews")
			return
		}
		sendList(w, newReviewList(reviews, start))
	}
}

// readReview reads a posted review: its text, labels and the reviewer's thumb for the level
func readReview(w http.ResponseWriter, r *http.Request) (slot.Review, bool) {
	var review slot.Review
	body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	if err != nil {
		utils.HttpLog(w, http.StatusBadRequest, "Failed to read the review")
		return review, false
	}
	if err := xml.Unmarshal(body, &review); err != nil || review.Thumb < -1 || review.Thumb > 1 {
		utils.HttpLog(w, http.StatusBadRequest, "Invalid review")
		return review, false
	}
	return review, true
}

// PostReviewHandler answers postReview/{slotType}/{id}: a player writes, or rewrites, their review
// of a level, and their thumb for it. It's refused (403) when the config turns level reviews off,
// and (400) for a level the player hasn't played or published themselves, as Refresh refuses them.
// Reviews over db.CommentLimit are cut short. It answers with the review.
func PostReviewHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !slot.LevelFeatures.Reviews {
			utils.HttpLog(w, http.StatusForbidden, "Level reviews are disabled")
			return
		}
		id, ok := userLevelID(r)
		if !ok {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid level")
			return
		}
		review, ok := readReview(w, r)
		if !ok {
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		err = db.PostReview(conn, id, session.UserID, review.Text, slot.ParseLabels(review.Labels), int(review.Thumb))
		switch {
		case err == nil:
		case errors.Is(err, pgx.ErrNoRows):
			utils.HttpLog(w, http.StatusNotFound, "Level not found")
			return
		case errors.Is(err, db.ErrNotPlayed), errors.Is(err, db.ErrOwnLevel):
			utils.HttpLog(w, http.StatusBadRequest, err.Error())
			return
		default:
			slog.Error("Failed to post review", slog.Uint64("level", id), slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to post review")
			return
		}

		posted, err := db.GetYourReview(conn, id, session.UserID)
		if err != nil || posted == nil {
			slog.Error("Failed to get the posted review", slog.Uint64("level", id), slog.Any("error", err))
			return
		}
		if err := utils.XMLMarshal(w, NewReview(*posted)); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// RateReviewHandler answers rateReview/{slotType}/{id}/{username}?rating=: a thumb up (1), down
// (-1), or taken back (0) for a player's review of a level
func RateReviewHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := userLevelID(r)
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
		err = db.RateReview(conn, id, r.PathValue("username"), session.UserID, rating)
		switch {
		case err == nil:
		case errors.Is(err, pgx.ErrNoRows):
			utils.HttpLog(w, http.StatusNotFound, "No such review")
		case errors.Is(err, db.ErrOwnReview):
			utils.HttpLog(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error("Failed to rate review", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to rate review")
		}
	}
}

// DeleteReviewHandler answers deleteReview/{slotType}/{id}/{username}: a review's author deletes it,
// or the level's creator does, and then it stays, shown as deleted by the level's creator
func DeleteReviewHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := userLevelID(r)
		if !ok {
			utils.HttpLog(w, http.StatusBadRequest, "Invalid level")
			return
		}
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		err = db.DeleteReview(conn, id, r.PathValue("username"), session.UserID)
		switch {
		case err == nil:
		case errors.Is(err, pgx.ErrNoRows):
			utils.HttpLog(w, http.StatusBadRequest, "No such review")
		case errors.Is(err, db.ErrNotLevelCreator):
			slog.Warn("Player tried to delete a review of someone else's level", slog.String("user", session.Username), slog.Uint64("level", id))
			utils.HttpLog(w, http.StatusUnauthorized, err.Error())
		default:
			slog.Error("Failed to delete review", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to delete review")
		}
	}
}
