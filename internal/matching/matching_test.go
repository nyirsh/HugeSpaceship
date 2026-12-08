package matching

import (
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	cases := []struct {
		body, method string
		check        func(RoomData) bool
	}{
		// Captured from the Vita
		{`[UpdateMyPlayerData,["Player":"nyirsh-","MoveConnected":false]]`, "UpdateMyPlayerData",
			func(d RoomData) bool { return d.Player == "nyirsh-" && d.slots() == nil }},
		{`[UpdateMyPlayerData,["Player":"nyirsh-","Slot":[5,0],"RoomState":0,"Comp":0,"MoveConnected":false]]`, "UpdateMyPlayerData",
			func(d RoomData) bool {
				return len(d.slots()) == 1 && d.slots()[0][0] == 5 && d.RoomState != nil && *d.RoomState == 0
			}},
		// The game sends PassedNoJoinPoint as a number when it enters a level
		{`[UpdateMyPlayerData,["Player":"nyirsh-","Slot":[1,2],"RoomState":1,"PassedNoJoinPoint":0,"Comp":0,"MoveConnected":false]]`, "UpdateMyPlayerData",
			func(d RoomData) bool {
				return d.slots()[0][1] == 2 && d.PassedNoJoinPoint != nil && !bool(*d.PassedNoJoinPoint)
			}},
		{`[CreateRoom,["Players":["nyirsh-"],"NAT":[2],"Slots":[[1,2]],"RoomState":1,"HostMood":3,"PassedNoJoinPoint":1,"Location":[0xc0a86b14],"Language":1,"BuildVersion":0,"Search":"Cool"]]`, "CreateRoom",
			func(d RoomData) bool { return d.Slots[0][1] == 2 && bool(*d.PassedNoJoinPoint) && *d.HostMood == 3 }},
		{`[CreateRoom,["PassedNoJoinPoint":true]]`, "CreateRoom",
			func(d RoomData) bool { return bool(*d.PassedNoJoinPoint) }},
		{`[UpdatePlayersInRoom,["Players":["nyirsh-"]]]`, "UpdatePlayersInRoom",
			func(d RoomData) bool { return len(d.Players) == 1 && d.Players[0] == "nyirsh-" }},
		// Addresses are bare hex, sometimes mangled, and are dropped
		{`[FindBestRoom,["Players":["a"],"Reservations":["0"],"NAT":[2],"Slots":[[5,0]],"Location":[0x17257bc9,"0.0.0.0"0x1],"Language":1]]`, "FindBestRoom",
			func(d RoomData) bool { return d.nat() == 2 && len(d.Slots) == 1 }},
		{`[CreateRoom,["Location":[0x17257bc9],"Slots":[[1,42]]]]`, "CreateRoom",
			func(d RoomData) bool { return len(d.Slots) == 1 && d.Slots[0][1] == 42 && d.nat() == NATOpen }},
	}
	for _, c := range cases {
		method, data, err := Parse(c.body)
		if err != nil || method != c.method || !c.check(data) {
			t.Errorf("Parse(%s) = %q, %+v, %v", c.body, method, data, err)
		}
	}
	for _, bad := range []string{"", "[", "[,]", "[UpdateMyPlayerData]", `[UpdateMyPlayerData,"x"]`, `[A,["x":]]`, `[A,["PassedNoJoinPoint":"yes"]]`} {
		if _, _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) didn't fail", bad)
		}
	}
}

func testStore() (*Store, *time.Time) {
	now := time.Unix(1000, 0)
	s := NewStore()
	s.now = func() time.Time { return now }
	return s, &now
}

func player(name string) Player {
	return Player{Username: name, Domain: 1, Game: "LBPV", Platform: "PSVita"}
}

func run(t *testing.T, s *Store, p Player, body string) (int, *RoomMatch) {
	t.Helper()
	method, data, err := Parse(body)
	if err != nil {
		t.Fatalf("Parse(%s): %v", body, err)
	}
	return s.Execute(method, data, p)
}

func TestRooms(t *testing.T) {
	s, now := testStore()
	a, b, c := player("a"), player("b"), player("c")

	if status, _ := run(t, s, a, `[UpdateMyPlayerData,["Player":"a","Slot":[1,7]]]`); status != StatusOK {
		t.Fatalf("UpdateMyPlayerData = %d", status)
	}
	run(t, s, b, `[CreateRoom,["Slots":[[1,9]]]]`)
	run(t, s, c, `[CreateRoom,["Slots":[[1,9]]]]`)
	if got := s.BusiestLevels(1); len(got) != 2 || got[0] != (LevelPlayers{9, 2}) || got[1] != (LevelPlayers{7, 1}) {
		t.Errorf("BusiestLevels = %v", got)
	}

	// b joins c: one room of two in level 9
	run(t, s, c, `[UpdatePlayersInRoom,["Players":["c","b"]]]`)
	if n := s.PlayersInLevel(1, SlotOnline, 9); n != 2 {
		t.Errorf("PlayersInLevel(9) = %d", n)
	}
	if n := len(s.rooms); n != 2 {
		t.Errorf("%d rooms, want 2: b's own room was empty", n)
	}
	// Only the host says where a room is
	if status, _ := run(t, s, b, `[UpdateMyPlayerData,["Slot":[1,7]]]`); status != StatusUnauthorized {
		t.Errorf("guest's UpdateMyPlayerData = %d", status)
	}
	if status, _ := run(t, s, a, `[UpdateMyPlayerData,["Slots":[[1,7],[1,8]]]]`); status != StatusBadRequest {
		t.Errorf("two levels = %d", status)
	}
	// Another domain sees nothing
	if got := s.BusiestLevels(2); len(got) != 0 {
		t.Errorf("BusiestLevels(2) = %v", got)
	}

	// b dives into a's room
	status, match := run(t, s, b, `[FindBestRoom,["Players":["b"],"NAT":[2],"Slots":[[1,7]]]]`)
	if status != StatusOK || match == nil {
		t.Fatalf("FindBestRoom = %d, %v", status, match)
	}
	// b's own room is c's, so it's them two and a
	if len(match.Players) != 3 || match.Players[0] != (MatchedPlayer{"a", 0}) || match.Slots[0][1] != 7 {
		t.Errorf("FindBestRoom match = %+v", match)
	}
	if status, _ := run(t, s, b, `[FindBestRoom,["Slots":[[1,1234]]]]`); status != StatusNotFound {
		t.Errorf("FindBestRoom for an empty level = %d", status)
	}
	if status, _ := run(t, s, player("d"), `[FindBestRoom,["Slots":[[1,7]]]]`); status != StatusBadRequest {
		t.Errorf("FindBestRoom without a room = %d", status)
	}
	if status, _ := run(t, s, a, `[NotAMethod,["Player":"a"]]`); status != StatusBadRequest {
		t.Errorf("unknown method = %d", status)
	}

	// c logs out: b is left in c's old room
	s.Leave(c)
	if n := s.PlayersInLevel(1, SlotOnline, 9); n != 1 {
		t.Errorf("after c left, PlayersInLevel(9) = %d", n)
	}

	// a keeps sending its heartbeat, the other room's host doesn't
	*now = now.Add(2 * time.Minute)
	run(t, s, a, `[UpdateMyPlayerData,["Player":"a"]]`)
	*now = now.Add(2 * time.Minute)
	if got := s.BusiestLevels(1); len(got) != 1 || got[0].LevelID != 7 {
		t.Errorf("after expiry, BusiestLevels = %v", got)
	}
}
