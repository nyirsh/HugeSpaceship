package slots

import (
	"encoding/xml"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	httpUtils "github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

func UploadScoreHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			panic(err)
		}
		fmt.Println(string(data))
	}
}

// ScoreList is a level's scoreboard: the player's own best and rank, and the top scores
type ScoreList struct {
	XMLName        xml.Name `xml:"scores"`
	YourScore      int64    `xml:"yourScore,attr"`
	YourRank       uint64   `xml:"yourRank,attr"`
	TotalNumScores uint64   `xml:"totalNumScores,attr"`
}

// TopScoresHandler answers the game's scoreboards: topscores, friendscores, nearscores and
// topchallengescores, each /{slotType}/{id}/{type}, where type is the kind of scoreboard (1 to 4
// players, or the game's others, which Lighthouse also accepts whatever they are).
// topchallengescores has the challenge's ID before the type, and the Vita posts nearscores with a
// <playerIds> body, which is ignored. Uploaded scores aren't stored yet, so every scoreboard is empty.
func TopScoresHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, idOK := parseSlotID(r)
		_, err := strconv.ParseInt(r.PathValue("type"), 10, 32)
		if challenge := r.PathValue("challengeId"); err == nil && challenge != "" {
			_, err = strconv.ParseInt(challenge, 10, 64)
		}
		if !idOK || !slotTypeWithID(r.PathValue("slotType")) || err != nil {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid scoreboard")
			return
		}
		if err := httpUtils.XMLMarshal(w, &ScoreList{}); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}
