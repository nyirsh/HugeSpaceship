package db

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NotificationSeverity is how serious a notification is; the values match the notification_severity type
type NotificationSeverity string

const (
	NotificationInfo       NotificationSeverity = "info"
	NotificationWarning    NotificationSeverity = "warning"
	NotificationModeration NotificationSeverity = "moderation"
)

func (s NotificationSeverity) Valid() bool {
	return s == NotificationInfo || s == NotificationWarning || s == NotificationModeration
}

// Notification is a message for one player, or for every player when it is global
type Notification struct {
	ID       int64
	Severity NotificationSeverity
	Text     string
}

// maxNotificationsPerPoll caps how many notifications one poll from the game delivers; the rest
// wait for the next poll
const maxNotificationsPerPoll = 20

// CreateNotification stores a notification for userID, or for every player when userID is not
// valid. A nil expiresAt means it never expires.
func CreateNotification(conn *pgxpool.Conn, userID uuid.NullUUID, severity NotificationSeverity, text string, expiresAt *time.Time) (id int64, err error) {
	if !severity.Valid() {
		return 0, errors.New("invalid notification severity: " + string(severity))
	}
	if text == "" {
		return 0, errors.New("notification text is empty")
	}
	err = conn.QueryRow(context.Background(),
		`INSERT INTO notifications (user_id, severity, text, expires_at) VALUES ($1, $2, $3, $4) RETURNING id`,
		userID, string(severity), text, expiresAt).Scan(&id)
	return id, err
}

// deliverNotificationsSQL picks the player's own and the global notifications that haven't
// expired and haven't been sent to them yet, records them as sent, and returns them. The
// ON CONFLICT and the join mean that two polls at once never send the same notification twice.
const deliverNotificationsSQL = `
WITH pending AS (
    SELECT n.id, n.severity, n.text
    FROM notifications n
    WHERE (n.user_id = $1 OR n.user_id IS NULL)
      AND (n.expires_at IS NULL OR n.expires_at > now())
      AND NOT EXISTS (SELECT 1 FROM notification_deliveries d WHERE d.notification_id = n.id AND d.user_id = $1)
    ORDER BY n.created_at, n.id
    LIMIT $2
), delivered AS (
    INSERT INTO notification_deliveries (notification_id, user_id)
    SELECT id, $1 FROM pending
    ON CONFLICT DO NOTHING
    RETURNING notification_id
)
SELECT p.id, p.severity::text, p.text
FROM pending p JOIN delivered d ON d.notification_id = p.id
ORDER BY p.id`

// DeliverNotifications returns the notifications userID hasn't been sent yet, oldest first, and
// marks them as sent
func DeliverNotifications(conn *pgxpool.Conn, userID uuid.UUID) ([]Notification, error) {
	rows, err := conn.Query(context.Background(), deliverNotificationsSQL, userID, maxNotificationsPerPoll)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (n Notification, err error) {
		var severity string
		err = row.Scan(&n.ID, &severity, &n.Text)
		n.Severity = NotificationSeverity(severity)
		return n, err
	})
}
