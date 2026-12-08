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

// TopScoresHandler answers topscores/{slotType}/{id}/{type}, a level's scoreboard for type, the
// number of players. Uploaded scores aren't stored yet, so every scoreboard is empty.
func TopScoresHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, idOK := parseSlotID(r)
		players, err := strconv.ParseUint(r.PathValue("type"), 10, 8)
		if !idOK || !slotTypeWithID(r.PathValue("slotType")) || err != nil || players < 1 || players > 4 {
			httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid scoreboard")
			return
		}
		if err := httpUtils.XMLMarshal(w, &ScoreList{}); err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}
