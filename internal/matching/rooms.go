// Package matching keeps the rooms players are in, from the game's /match messages, in memory: who
// is in which level, for the busiest levels, level player counts and dive in. It follows Refresh's
// MatchService (https://github.com/LittleBigRefresh/Refresh).
package matching

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/HugeSpaceship/HugeSpaceship/internal/model/common"
)

// SlotType is the kind of level a room is in, as /match messages give it
type SlotType int

const (
	SlotStory           SlotType = 0
	SlotOnline          SlotType = 1 // a level players published
	SlotMoon            SlotType = 2
	SlotPod             SlotType = 5
	SlotDLC             SlotType = 8
	SlotStoryAdventure  SlotType = 11
	SlotOnlineAdventure SlotType = 12
	SlotMoonAdventure   SlotType = 15
)

// NAT types, as the game reports its own
const (
	NATOpen     = 1
	NATModerate = 2
	NATStrict   = 3
)

// roomExpiry is how long a room lasts without a message from its host. The game sends
// UpdateMyPlayerData every few seconds while it is online.
const roomExpiry = 3 * time.Minute

// Player is who sent a /match message
type Player struct {
	Username string
	Domain   uint
	Game     string
	Platform string
}

// Room is a group of players playing together. The first player is the host.
type Room struct {
	ID                uint64
	Domain            uint
	Game              string
	Platform          string
	Players           []string
	NAT               int
	LevelType         SlotType
	LevelID           int
	State             int
	Mood              int
	PassedNoJoinPoint bool
	lastContact       time.Time
}

func (r *Room) host() string {
	if len(r.Players) == 0 {
		return ""
	}
	return r.Players[0]
}

func (r *Room) has(username string) bool {
	return slices.Contains(r.Players, username)
}

// sameGame reports whether a room is on the player's game and platform, so they could play together
func (r *Room) sameGame(p Player) bool {
	return r.Domain == p.Domain && r.Game == p.Game && r.Platform == p.Platform
}

// Store holds every room. Its zero value isn't usable: make one with NewStore.
type Store struct {
	mu     sync.Mutex
	rooms  []*Room
	nextID uint64
	now    func() time.Time
}

func NewStore() *Store {
	return &Store{now: time.Now}
}

// Rooms is the server's room store
var Rooms = NewStore()

// removeExpired drops rooms nobody is in, or whose host stopped sending messages. Callers hold mu.
func (s *Store) removeExpired() {
	now := s.now()
	s.rooms = slices.DeleteFunc(s.rooms, func(r *Room) bool {
		return len(r.Players) == 0 || now.After(r.lastContact.Add(roomExpiry))
	})
}

// roomOf finds the room the player is in on their game and platform. Callers hold mu.
func (s *Store) roomOf(p Player) *Room {
	for _, r := range s.rooms {
		if r.sameGame(p) && r.has(p.Username) {
			return r
		}
	}
	return nil
}

// create makes a room with the player as its host. Callers hold mu.
func (s *Store) create(p Player, nat int, passedNoJoinPoint bool) *Room {
	s.nextID++
	r := &Room{
		ID: s.nextID, Domain: p.Domain, Game: p.Game, Platform: p.Platform,
		Players: []string{p.Username}, NAT: nat, LevelType: SlotPod,
		PassedNoJoinPoint: passedNoJoinPoint, lastContact: s.now(),
	}
	s.rooms = append(s.rooms, r)
	return r
}

func (s *Store) roomOrCreate(p Player, nat int, passedNoJoinPoint bool) *Room {
	if r := s.roomOf(p); r != nil {
		return r
	}
	return s.create(p, nat, passedNoJoinPoint)
}

// removeFromRooms takes a player out of every room on the same game and platform but keep. Callers
// hold mu.
func (s *Store) removeFromRooms(p Player, keep *Room) {
	for _, r := range s.rooms {
		if r != keep && r.sameGame(p) {
			r.Players = slices.DeleteFunc(r.Players, func(name string) bool { return name == p.Username })
		}
	}
}

// Leave takes a player out of every room, when they log out
func (s *Store) Leave(p Player) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeFromRooms(p, nil)
	s.removeExpired()
}

// PlayersInLevel counts the players in a level
func (s *Store) PlayersInLevel(domain uint, levelType SlotType, levelID int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeExpired()
	count := 0
	for _, r := range s.rooms {
		if r.Domain == domain && r.LevelType == levelType && r.LevelID == levelID {
			count += len(r.Players)
		}
	}
	return count
}

// LevelPlayers is a level and how many players are in it
type LevelPlayers struct {
	LevelID int
	Players int
}

// BusiestLevels lists the published levels players are in, the most players first, then the
// newest. Refresh's busiest category lists these too.
func (s *Store) BusiestLevels(domain uint) []LevelPlayers {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeExpired()
	counts := map[int]int{}
	for _, r := range s.rooms {
		if r.Domain == domain && r.LevelType == SlotOnline && r.LevelID > 0 {
			counts[r.LevelID] += len(r.Players)
		}
	}
	levels := make([]LevelPlayers, 0, len(counts))
	for id, n := range counts {
		levels = append(levels, LevelPlayers{LevelID: id, Players: n})
	}
	slices.SortFunc(levels, func(a, b LevelPlayers) int {
		return cmp.Or(cmp.Compare(b.Players, a.Players), cmp.Compare(b.LevelID, a.LevelID))
	})
	return levels
}

// Status codes a /match method answers with, as Refresh's do
const (
	StatusOK           = 200
	StatusBadRequest   = 400
	StatusUnauthorized = 401
	StatusNotFound     = 404
)

// MatchedPlayer is a player in a room FindBestRoom found. MatchingRes is 0 for a player in the found
// room and 1 for one in the searcher's own room.
type MatchedPlayer struct {
	PlayerID    string `json:"PlayerId"`
	MatchingRes int    `json:"matching_res"`
}

// RoomMatch is FindBestRoom's answer when it finds a room
type RoomMatch struct {
	Players   []MatchedPlayer `json:"Players"`
	Slots     [][]int         `json:"Slots"`
	RoomState int             `json:"RoomState"`
	HostMood  int             `json:"HostMood"`
}

// levelFrom reads the level a message names. A message names one level at most.
func levelFrom(data RoomData) (slot []int, ok bool) {
	slots := data.slots()
	if len(slots) > 1 {
		return nil, false
	}
	for _, slot := range slots {
		if len(slot) != 2 {
			return nil, false
		}
		return slot, true
	}
	return nil, true
}

// applyRoomData sets what a host's message says about their room. Callers hold mu.
func applyRoomData(r *Room, data RoomData, slot []int) {
	if data.RoomState != nil {
		r.State = *data.RoomState
	}
	if slot != nil {
		r.LevelType, r.LevelID = SlotType(slot[0]), slot[1]
	}
	if data.HostMood != nil {
		r.Mood = *data.HostMood
	} else if data.Mood != nil {
		r.Mood = *data.Mood
	}
}

// Execute runs a /match method for the player. It answers with a status code, and the room found
// for FindBestRoom.
func (s *Store) Execute(method string, data RoomData, p Player) (int, *RoomMatch) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeExpired()

	switch method {
	case "UpdateMyPlayerData":
		// The game's heartbeat, which also says which level the host is in
		r := s.roomOrCreate(p, data.nat(), false)
		if r.host() != p.Username {
			return StatusUnauthorized, nil
		}
		slot, ok := levelFrom(data)
		if !ok {
			return StatusBadRequest, nil
		}
		applyRoomData(r, data, slot)
		if data.PassedNoJoinPoint != nil {
			r.PassedNoJoinPoint = bool(*data.PassedNoJoinPoint)
		}
		r.lastContact = s.now()
		return StatusOK, nil

	case "CreateRoom":
		passed := data.PassedNoJoinPoint != nil && bool(*data.PassedNoJoinPoint)
		r := s.roomOrCreate(p, data.nat(), passed)
		if r.host() != p.Username {
			// The player leaves the room they joined to host their own
			s.removeFromRooms(p, nil)
			r = s.create(p, data.nat(), passed)
		}
		slot, ok := levelFrom(data)
		if !ok {
			return StatusBadRequest, nil
		}
		applyRoomData(r, data, slot)
		r.lastContact = s.now()
		return StatusOK, nil

	case "UpdatePlayersInRoom":
		if data.Players == nil {
			return StatusBadRequest, nil
		}
		r := s.roomOrCreate(p, data.nat(), false)
		for _, name := range data.Players {
			if name == "" || r.has(name) {
				continue
			}
			s.removeFromRooms(Player{Username: name, Domain: p.Domain, Game: p.Game, Platform: p.Platform}, r)
			r.Players = append(r.Players, name)
		}
		r.lastContact = s.now()
		return StatusOK, nil

	case "FindBestRoom":
		return s.findBestRoom(data, p)
	}
	return StatusBadRequest, nil
}

// findBestRoom picks a room for the player to dive into. Callers hold mu.
func (s *Store) findBestRoom(data RoomData, p Player) (int, *RoomMatch) {
	own := s.roomOf(p)
	if own == nil {
		return StatusBadRequest, nil // the game makes its room before it searches
	}

	var userLevels, storyLevels []int
	for _, slot := range data.slots() {
		if len(slot) != 2 {
			return StatusBadRequest, nil
		}
		if slot[1] == 0 {
			continue
		}
		switch SlotType(slot[0]) {
		case SlotOnline:
			userLevels = append(userLevels, slot[1])
		case SlotStory:
			storyLevels = append(storyLevels, slot[1])
		}
	}
	// Refresh found the Vita sends many user levels when it means any
	if p.Game == string(common.LBPV) && len(userLevels) > 1 {
		userLevels = nil
	}
	strict := len(data.NAT) > 0 && data.NAT[0] == NATStrict

	var found []*Room
	for _, r := range s.rooms {
		if r == own || !r.sameGame(p) || len(own.Players)+len(r.Players) > 4 {
			continue
		}
		if len(userLevels) > 0 && (r.LevelType != SlotOnline || !slices.Contains(userLevels, r.LevelID)) {
			continue
		}
		if len(storyLevels) > 0 && (r.LevelType != SlotStory || !slices.Contains(storyLevels, r.LevelID)) {
			continue
		}
		if strict && r.NAT != NATOpen {
			continue
		}
		found = append(found, r)
	}
	if len(found) == 0 {
		return StatusNotFound, nil
	}

	// Rooms in a better mood, and that players can still join, come first, and a random pick leans
	// strongly towards the start of the list
	rand.Shuffle(len(found), func(i, j int) { found[i], found[j] = found[j], found[i] })
	slices.SortStableFunc(found, func(a, b *Room) int {
		return cmp.Or(cmp.Compare(b.Mood, a.Mood), cmp.Compare(boolInt(a.PassedNoJoinPoint), boolInt(b.PassedNoJoinPoint)))
	})
	weighted := 1 - math.Cbrt(1-rand.Float64())
	room := found[min(len(found)-1, int(weighted*float64(len(found))))]

	match := &RoomMatch{
		Slots:     [][]int{{int(room.LevelType), room.LevelID}},
		RoomState: room.State,
		HostMood:  room.Mood,
	}
	for _, name := range room.Players {
		match.Players = append(match.Players, MatchedPlayer{PlayerID: name, MatchingRes: 0})
	}
	for _, name := range own.Players {
		match.Players = append(match.Players, MatchedPlayer{PlayerID: name, MatchingRes: 1})
	}
	return StatusOK, match
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
