package controllers

import (
	"bytes"
	"encoding/xml"
	"io"
	"log/slog"
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

// writeNotifications writes the notifications one after another, as the game expects them, with
// no root element. With none, it writes nothing.
func writeNotifications(w io.Writer, notifications []db.Notification) error {
	buf := new(bytes.Buffer)
	for _, n := range notifications {
		b, err := xml.Marshal(&lbp_xml.Notification{
			Type: lbp_xml.NotificationTypeModeration, // the only type the game is known to show
			Text: n.Text,
		})
		if err != nil {
			return err
		}
		buf.Write(b)
	}
	_, err := w.Write(buf.Bytes())
	return err
}

// NotificationController sends the player the notifications they haven't seen yet, their own and
// global ones. The game polls this endpoint; each notification is sent once.
func NotificationController() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := utils.GetContextValue[auth.Session](r.Context(), "session")
		conn, err := db.GetRequestConnection(r)
		if err != nil {
			panic(err)
		}

		notifications, err := db.DeliverNotifications(conn, session.UserID)
		if err != nil {
			slog.Error("Failed to get notifications", slog.Any("error", err))
			utils.HttpLog(w, http.StatusInternalServerError, "Failed to get notifications")
			return
		}

		w.Header().Set("Content-Type", "text/xml")
		w.WriteHeader(http.StatusOK)
		if err := writeNotifications(w, notifications); err != nil {
			slog.Error("Failed to send notifications", slog.Any("error", err))
		}
	}
}
