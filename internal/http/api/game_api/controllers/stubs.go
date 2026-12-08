package controllers

import (
	"encoding/xml"
	"log/slog"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

func StubEndpoint() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}
}

// EmptyList is a paginated list with nothing in it, such as <favouriteSlots total="0" hint_start="0"/>
type EmptyList struct {
	XMLName   xml.Name
	Total     uint64 `xml:"total,attr"`
	HintStart uint64 `xml:"hint_start,attr"`
}

// EmptyListHandler answers with an empty list named element, for the lists the server doesn't keep
// yet (hearted levels and players, the play-later queue), so the game shows them empty rather than
// failing.
func EmptyListHandler(element string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := utils.XMLMarshal(w, &EmptyList{XMLName: xml.Name{Local: element}})
		if err != nil {
			slog.Error("Failed to send response", slog.Any("error", err))
		}
	}
}

// TelemetryConfigHandler answers t_conf: the game asks whether to send telemetry, and the server
// doesn't collect it.
func TelemetryConfigHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		_, _ = w.Write([]byte("<t_enable>false</t_enable>"))
	}
}
