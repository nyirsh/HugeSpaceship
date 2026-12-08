package slot

import "encoding/xml"

// ReviewSlot is the level a review is of: <slot_id type="user">2</slot_id>
type ReviewSlot struct {
	Type string `xml:"type,attr"`
	ID   int64  `xml:",chardata"`
}

// Review is a review as the game reads and posts them, in Refresh's order. Thumb is the reviewer's
// own thumb for the level; DeletedBy is none, moderator or level_author.
type Review struct {
	XMLName    xml.Name   `xml:"review"`
	ID         int64      `xml:"id"`
	Slot       ReviewSlot `xml:"slot_id"`
	Reviewer   string     `xml:"reviewer"`
	Timestamp  int64      `xml:"timestamp"` // Unix milliseconds
	Labels     string     `xml:"labels"`
	Deleted    bool       `xml:"deleted"`
	DeletedBy  string     `xml:"deleted_by"`
	Text       string     `xml:"text"`
	Thumb      int64      `xml:"thumb"`
	ThumbsUp   int64      `xml:"thumbsup"`
	ThumbsDown int64      `xml:"thumbsdown"`
	YourThumb  int64      `xml:"yourthumb"`
}

// YourReview is the viewer's own review on a level's page
type YourReview struct {
	Review
	XMLName xml.Name `xml:"yourReview"`
}
