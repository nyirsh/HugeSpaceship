package slots

import (
	"encoding/xml"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	httpUtils "github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/jackc/pgx/v5"
)

// The highest score the game can reach, as Refresh limits it
const maxScore = 16_000_000

// UploadedScore is the game's score upload: the Vita sends host, type, playerIds and score
type UploadedScore struct {
	XMLName   xml.Name `xml:"playRecord"`
	Host      bool     `xml:"host"`
	Type      int      `xml:"type"`
	PlayerIDs []string `xml:"playerIds"`
	Score     int64    `xml:"score"`
}

// playerNames is the names in playerIds, which may be one element of names joined by commas or
// colons (versus levels), without blanks or repeats
func (s UploadedScore) playerNames() []string {
	var names []string
	for _, field := range s.PlayerIDs {
		for _, name := range strings.FieldsFunc(field, func(r rune) bool { return r == ',' || r == ':' }) {
			name = strings.TrimSpace(name)
			if name != "" && !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

// validate checks an upload the way Refresh does: a score the game can reach, a type of 1 to 4
// players or 7 (versus), no more players than the type says, and the uploader among them. It
// returns the type to store: versus scores are stored by their number of players.
func (s UploadedScore) validate(uploader string) (int, bool) {
	names := s.playerNames()
	if s.Score < 0 || s.Score > maxScore || ((s.Type < 1 || s.Type > 4) && s.Type != 7) ||
		len(names) == 0 || len(names) > 4 || !slices.Contains(names, uploader) {
		return 0, false
	}
	if s.Type == 7 {
		return len(names), true
	}
	return s.Type, s.Type >= len(names)
}

// PlayRecord is one score on a scoreboard
type PlayRecord struct {
	XMLName    xml.Name `xml:"playRecord"`
	Type       int      `xml:"type"`
	PlayerIDs  string   `xml:"playerIds"`
	MainPlayer string   `xml:"mainPlayer"`
	Score      int64    `xml:"score"`
	Rank       uint64   `xml:"rank"`
}

// ScoreList is a page of a level's scoreboard: the player's own best and rank, and the scores on
// the page. The root is scores, or scoreboardSegment for the answer to an upload.
type ScoreList struct {
	XMLName        xml.Name
	YourScore      int64        `xml:"yourScore,attr"`
	YourRank       uint64       `xml:"yourRank,attr"`
	TotalNumScores uint64       `xml:"totalNumScores,attr"`
	Scores         []PlayRecord `xml:"playRecord"`
}

func newScoreList(root string, page db.ScoreboardPage) ScoreList {
	list := ScoreList{XMLName: xml.Name{Local: root}, YourScore: page.YourScore, YourRank: page.YourRank,
		TotalNumScores: page.Total, Scores: []PlayRecord{}}
	for _, score := range page.Scores {
		list.Scores = append(list.Scores, PlayRecord{Type: score.Type, PlayerIDs: strings.Join(score.Players, ","),
			MainPlayer: score.MainPlayer, Score: score.Score, Rank: score.Rank})
	}
	return list
}

// scoreboardFromRequest reads {slotType}/{id} and, unless upload, {type} (and topchallengescores'
// {challengeId}) from the path
func scoreboardFromRequest(r *http.Request, upload bool) (db.Scoreboard, bool) {
	id, idOK := parseSlotID(r)
	domain, _ := r.Context().Value("domain").(uint) // the game API's middleware always sets it
	board := db.Scoreboard{Domain: domain, SlotType: r.PathValue("slotType"), SlotID: id}
	if !idOK || !slotTypeWithID(board.SlotType) {
		return board, false
	}
	if upload {
		return board, true
	}
	scoreType, err := strconv.Atoi(r.PathValue("type"))
	if challenge := r.PathValue("challengeId"); err == nil && challenge != "" {
		_, err = strconv.ParseInt(challenge, 10, 64)
	}
	board.Type = scoreType
	return board, err == nil
}

// UploadScoreHandler answers scoreboard/{slotType}/{id}: the game uploads a score when a level is
// finished, and gets back the scores around the player's best
func UploadScoreHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		board, ok := scoreboardFromRequest(r, true)
		if !ok {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid level")
			return
		}
		upload, err := httpUtils.XMLUnmarshal[UploadedScore](r)
		if err != nil {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid score")
			return
		}
		session := httpUtils.GetContextValue[auth.Session](r.Context(), "session")
		board.Type, ok = upload.validate(session.Username)
		if !ok {
			slog.Warn("Rejected a score", slog.String("user", session.Username), slog.Int("type", upload.Type),
				slog.Int64("score", upload.Score), slog.Int("players", len(upload.playerNames())))
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid score")
			return
		}

		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		if board.SlotType == "user" {
			if _, err := db.GetLevelOwner(conn, board.SlotID); errors.Is(err, pgx.ErrNoRows) {
				httpUtils.HttpLog(w, http.StatusNotFound, "Level not found")
				return
			} else if err != nil {
				slog.Error("Failed to look up level", slog.Any("error", err))
				httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to save score")
				return
			}
		}
		if err := db.SubmitScore(conn, board, session.UserID, upload.playerNames(), upload.Score, string(session.Platform)); err != nil {
			slog.Error("Failed to save score", slog.Any("error", err))
			httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to save score")
			return
		}
		page, err := db.GetScoreboard(conn, board, session.UserID, nil, 1, 5, true)
		if err != nil {
			slog.Error("Failed to get scores", slog.Any("error", err))
			httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to get scores")
			return
		}
		list := newScoreList("scoreboardSegment", page)
		if err := httpUtils.XMLMarshal(w, &list); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// scoresHandler answers one of the game's scoreboards, {slotType}/{id}/{type}: friends keeps the
// player's PSN friends and themselves, and aroundViewer starts the page just above the player
func scoresHandler(friends, aroundViewer bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		board, ok := scoreboardFromRequest(r, false)
		if !ok {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid scoreboard")
			return
		}
		start, size := lbp_xml.GetPage(r, 5, 30)
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}
		session := httpUtils.GetContextValue[auth.Session](r.Context(), "session")
		var names []string
		if friends {
			names, _, err = db.GetNpData(conn, session.UserID)
			if err != nil {
				slog.Error("Failed to get friends", slog.Any("error", err))
				httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to get scores")
				return
			}
			names = append(names, session.Username)
		}
		page, err := db.GetScoreboard(conn, board, session.UserID, names, start, size, aroundViewer)
		if err != nil {
			slog.Error("Failed to get scores", slog.Any("error", err))
			httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to get scores")
			return
		}
		list := newScoreList("scores", page)
		if err := httpUtils.XMLMarshal(w, &list); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// TopScoresHandler answers topscores/{slotType}/{id}/{type}: the best scores, by page. type is the
// number of players, or 5, 6 or 7 for the day's, the week's or all versus scores.
func TopScoresHandler() http.HandlerFunc { return scoresHandler(false, false) }

// FriendScoresHandler answers friendscores/{slotType}/{id}/{type}: the best scores of the player's
// PSN friends and their own
func FriendScoresHandler() http.HandlerFunc { return scoresHandler(true, false) }

// NearScoresHandler answers nearscores/{slotType}/{id}/{type}: the scores around the player's own.
// The Vita posts it with a <playerIds> body that names its developers' test accounts, which is
// ignored.
func NearScoresHandler() http.HandlerFunc { return scoresHandler(false, true) }

// ChallengeScoresHandler answers topchallengescores/{slotType}/{id}/{challengeId}/{type}. The server
// has no challenges, so the scoreboard is always empty.
func ChallengeScoresHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := scoreboardFromRequest(r, false); !ok {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid scoreboard")
			return
		}
		list := newScoreList("scores", db.ScoreboardPage{})
		if err := httpUtils.XMLMarshal(w, &list); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}
