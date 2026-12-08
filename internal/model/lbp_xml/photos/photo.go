package photos

import (
	"encoding/xml"
	"fmt"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/npdata"
	"strconv"
	"strings"
)

// Photos is an LBP XML friendly list of photos
type Photos struct {
	XMLName xml.Name `xml:"photos"`
	Photos  []Photo  `xml:"photo"`
}

// Photo is the structure for LBP photos
type Photo struct {
	XMLName   xml.Name      `xml:"photo"`
	Timestamp int64         `xml:"timestamp,attr"`
	ID        uint64        `xml:"id,omitempty"`
	Author    string        `xml:"author,omitempty"`
	Small     string        `xml:"small"`
	Medium    string        `xml:"medium"`
	Large     string        `xml:"large"`
	Plan      string        `xml:"plan"`
	Slot      PhotoSlot     `xml:"slot,omitempty"`
	Subjects  PhotoSubjects `xml:"subjects"`
}

// PhotoSubjects is an LBP XML friendly list of photo subjects
type PhotoSubjects struct {
	Subjects []PhotoSubject `xml:"subject"`
}

// PhotoSubject is a player within a photo: npHandle is empty for a local player, who has only a
// display name
type PhotoSubject struct {
	NpHandle    npdata.NpHandle `xml:"npHandle"`
	DisplayName string          `xml:"displayName"`
	Bounds      string          `xml:"bounds"`
}

// PhotoSubjectBounds encapsulates some utilities for parsing the comma seperated values in the xml
type PhotoSubjectBounds string

func (subject PhotoSubjectBounds) GetBounds() (x1, y1, x2, y2 float64, err error) {
	parts := strings.Split(string(subject), ",")
	if len(parts) != 4 {
		return 0, 0, 0, 0, fmt.Errorf("bounds %q: want 4 numbers", string(subject))
	}
	x1, err = strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return
	}
	y1, err = strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return
	}
	x2, err = strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return
	}
	y2, err = strconv.ParseFloat(parts[3], 64)
	return
}

// FormatBounds writes a subject's bounds as the game sends them: x1,y1,x2,y2
func FormatBounds(x1, y1, x2, y2 float32) string {
	f := func(v float32) string { return strconv.FormatFloat(float64(v), 'f', -1, 32) }
	return f(x1) + "," + f(y1) + "," + f(x2) + "," + f(y2)
}
