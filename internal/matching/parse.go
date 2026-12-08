package matching

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

// RoomData is what a /match message says. The game sends more (Location, Language, Search,
// MoveConnected and others) that rooms don't need.
type RoomData struct {
	Player            string   `json:"Player"`
	Players           []string `json:"Players"`
	NAT               []int    `json:"NAT"`
	Slot              []int    `json:"Slot"`
	Slots             [][]int  `json:"Slots"`
	RoomState         *int     `json:"RoomState"`
	HostMood          *int     `json:"HostMood"`
	Mood              *int     `json:"Mood"`
	PassedNoJoinPoint *Flag    `json:"PassedNoJoinPoint"`
}

// Flag is a yes or no the game sends as true or false, or as a number, 0 for no
type Flag bool

func (f *Flag) UnmarshalJSON(b []byte) error {
	var yes bool
	if err := json.Unmarshal(b, &yes); err == nil {
		*f = Flag(yes)
		return nil
	}
	var n float64
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*f = n != 0
	return nil
}

// slots is the levels a message names: the game sends either one Slot or a list of Slots
func (d RoomData) slots() [][]int {
	if d.Slot != nil {
		return [][]int{d.Slot}
	}
	return d.Slots
}

// nat is the player's NAT type, open if the message doesn't say
func (d RoomData) nat() int {
	if len(d.NAT) == 0 {
		return NATOpen
	}
	return d.NAT[0]
}

var errBadMessage = errors.New("not a match message")

// The players' addresses, which the game writes as bare hex numbers (sometimes mangled), so not
// JSON. Rooms don't need them.
var (
	locationThenComma = regexp.MustCompile(`"Location":\[[^\]]*\],`)
	location          = regexp.MustCompile(`,?"Location":\[[^\]]*\]`)
)

// Parse reads a /match message, which looks like [Method,["Key":value,...]]: a method name, then
// what would be a JSON object if its brackets were braces
func Parse(body string) (string, RoomData, error) {
	var data RoomData
	body = strings.TrimSpace(body)
	comma := strings.IndexByte(body, ',')
	if !strings.HasPrefix(body, "[") || comma < 2 {
		return "", data, errBadMessage
	}
	method := body[1:comma]
	rest := body[comma+1:]
	if !strings.HasPrefix(rest, "[") || !strings.HasSuffix(rest, "]]") {
		return method, data, errBadMessage
	}
	object := "{" + rest[1:len(rest)-2] + "}"
	object = locationThenComma.ReplaceAllString(object, "")
	object = location.ReplaceAllString(object, "")
	if err := json.Unmarshal([]byte(object), &data); err != nil {
		return method, data, err
	}
	return method, data, nil
}
