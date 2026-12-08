package npdata

import "encoding/xml"

// NpData is the player's PSN friends and blocked players, which the game sends after logging in:
// <npdata><friends><npHandle>name</npHandle>...</friends><blocked>...</blocked></npdata>
type NpData struct {
	XMLName xml.Name   `xml:"npdata"`
	Friends []NpHandle `xml:"friends>npHandle"`
	Blocked []NpHandle `xml:"blocked>npHandle"`
}
