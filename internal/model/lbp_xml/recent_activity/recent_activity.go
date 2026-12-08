// Package recent_activity is the game's recent activity (the stream): events grouped by the level or
// player they're about, then by the player who did them, as Refresh lays them out
package recent_activity

import (
	"encoding/xml"

	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
)

// Stream is a page of recent activity: start_timestamp is the newest time it covers and
// end_timestamp the oldest, where the game asks for the next page from. users and slots hold every
// player and level the events name.
type Stream struct {
	XMLName        xml.Name `xml:"stream"`
	StartTimestamp int64    `xml:"start_timestamp"`
	EndTimestamp   int64    `xml:"end_timestamp"`
	Groups         Groups   `xml:"groups"`
	Users          Users    `xml:"users"`
	Slots          Slots    `xml:"slots"`
}

type Groups struct {
	Groups []*Group `xml:"group"`
}

type Users struct {
	Users []*lbp_xml.User `xml:"user"`
}

type Slots struct {
	Slots []any `xml:"slot"`
}

// SlotID names a level: <slot_id type="user">12</slot_id>
type SlotID struct {
	Type string `xml:"type,attr"`
	ID   uint64 `xml:",chardata"`
}

// Group holds the events about one level (type level, slot_id) or player (type user, user_id),
// directly or in subgroups by the player who did them
type Group struct {
	XMLName   xml.Name `xml:"group"`
	Type      string   `xml:"type,attr"`
	Timestamp int64    `xml:"timestamp"`
	SlotID    *SlotID  `xml:"slot_id,omitempty"`
	UserID    string   `xml:"user_id,omitempty"`
	Events    *Events  `xml:"events,omitempty"`
	Subgroups *Groups  `xml:"subgroups,omitempty"`
}

type Events struct {
	Events []Event `xml:"event"`
}

// Event is one thing a player (actor) did, at a time in milliseconds. Level events name the level
// (object_slot_id), heart_user the player (object_user); play_level and score have the number of
// players (count), score the score, and publish_level whether it was republished.
type Event struct {
	XMLName   xml.Name `xml:"event"`
	Type      string   `xml:"type,attr"`
	Timestamp int64    `xml:"timestamp"`
	Actor     string   `xml:"actor"`
	Slot      *SlotID  `xml:"object_slot_id,omitempty"`
	User      string   `xml:"object_user,omitempty"`
	Count     int      `xml:"count,omitempty"`
	Score     *int64   `xml:"score,omitempty"`
	Republish *bool    `xml:"republish,omitempty"`
}

// NewsItem is a news post, as news/{id} sends it
type NewsItem struct {
	XMLName    xml.Name
	ID         int    `xml:"id"`
	Title      string `xml:"title"`
	Text       string `xml:"text"`
	Summary    string `xml:"summary,omitempty"`
	Date       int64  `xml:"date"`
	Image      Image  `xml:"image"`
	Category   string `xml:"category"`
	Background string `xml:"background,omitempty"`
}

type Image struct {
	Alignment string `xml:"alignment"`
}
