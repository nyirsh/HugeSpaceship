package moderation

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/textfilter"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

// maxFilterTextSize caps the text the game can send to be filtered, well above anything it writes
const maxFilterTextSize = 64 * 1024

// FilterHandler handles all text that can be moderated for the game: it answers with the text,
// filtered words censored
// Note: this is not used in LBPVita
func FilterHandler(filter *textfilter.Live) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		text, err := io.ReadAll(io.LimitReader(r.Body, maxFilterTextSize+1))
		if err != nil {
			utils.HttpLog(w, http.StatusBadRequest, "Failed to read text")
			return
		}
		if len(text) > maxFilterTextSize {
			utils.HttpLog(w, http.StatusRequestEntityTooLarge, "Text too long")
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if _, err := io.WriteString(w, filter.Filter(string(text))); err != nil {
			slog.Error("Failed to send filtered text", slog.Any("error", err))
		}
	}
}
