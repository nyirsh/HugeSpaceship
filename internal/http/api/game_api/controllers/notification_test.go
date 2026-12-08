package controllers

import (
	"bytes"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
)

func TestWriteNotifications(t *testing.T) {
	tests := []struct {
		in   []db.Notification
		want string
	}{
		{nil, ""},
		{
			[]db.Notification{{ID: 1, Severity: db.NotificationInfo, Text: "Hello"}},
			`<notification type="moderationNotification"><text>Hello</text></notification>`,
		},
		{
			[]db.Notification{
				{ID: 1, Severity: db.NotificationWarning, Text: "a < b & c"},
				{ID: 2, Severity: db.NotificationModeration, Text: "Second"},
			},
			`<notification type="moderationNotification"><text>a &lt; b &amp; c</text></notification>` +
				`<notification type="moderationNotification"><text>Second</text></notification>`,
		},
	}
	for _, test := range tests {
		buf := new(bytes.Buffer)
		if err := writeNotifications(buf, test.in); err != nil {
			t.Fatal(err)
		}
		if buf.String() != test.want {
			t.Errorf("got %q, want %q", buf.String(), test.want)
		}
	}
}
