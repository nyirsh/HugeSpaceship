package lbp_xml

import "encoding/xml"

// NotificationTypeModeration is the notification type the game shows as a message box
const NotificationTypeModeration = "moderationNotification"

// Notification is one notification as the game reads it; a response is several of these one after
// another, with no root element around them
type Notification struct {
	XMLName  xml.Name `xml:"notification"`
	Type     string   `xml:"type,attr"`
	Text     string   `xml:"text"`
	Extended string   `xml:"extended,omitempty"`
}
