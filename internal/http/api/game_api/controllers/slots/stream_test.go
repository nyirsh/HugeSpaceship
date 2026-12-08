package slots

import (
	"encoding/xml"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	ra "github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/recent_activity"
)

func TestGroupActivity(t *testing.T) {
	events := []db.ActivityEvent{
		{Type: "score", Timestamp: 50, Actor: "a", SlotType: "user", SlotID: 1, Count: 1, Score: 0},
		{Type: "play_level", Timestamp: 40, Actor: "a", SlotType: "user", SlotID: 1, Count: 1},
		{Type: "heart_user", Timestamp: 30, Actor: "b", Target: "a"},
		{Type: "play_level", Timestamp: 20, Actor: "b", SlotType: "user", SlotID: 1, Count: 1},
		{Type: "publish_level", Timestamp: 10, Actor: "a", SlotType: "developer", SlotID: 5},
	}
	groups := groupActivity(events)
	out, err := xml.Marshal(&ra.Groups{Groups: groups})
	if err != nil {
		t.Fatal(err)
	}
	want := `<Groups>` +
		`<group type="level"><timestamp>50</timestamp><slot_id type="user">1</slot_id><subgroups>` +
		`<group type="user"><timestamp>50</timestamp><user_id>a</user_id><events>` +
		`<event type="score"><timestamp>50</timestamp><actor>a</actor><object_slot_id type="user">1</object_slot_id><count>1</count><score>0</score></event>` +
		`<event type="play_level"><timestamp>40</timestamp><actor>a</actor><object_slot_id type="user">1</object_slot_id><count>1</count></event>` +
		`</events></group>` +
		`<group type="user"><timestamp>20</timestamp><user_id>b</user_id><events>` +
		`<event type="play_level"><timestamp>20</timestamp><actor>b</actor><object_slot_id type="user">1</object_slot_id><count>1</count></event>` +
		`</events></group></subgroups></group>` +
		`<group type="user"><timestamp>30</timestamp><user_id>a</user_id><subgroups>` +
		`<group type="user"><timestamp>30</timestamp><user_id>b</user_id><events>` +
		`<event type="heart_user"><timestamp>30</timestamp><actor>b</actor><object_user>a</object_user></event>` +
		`</events></group></subgroups></group>` +
		`<group type="level"><timestamp>10</timestamp><slot_id type="developer">5</slot_id><subgroups>` +
		`<group type="user"><timestamp>10</timestamp><user_id>a</user_id><events>` +
		`<event type="publish_level"><timestamp>10</timestamp><actor>a</actor><object_slot_id type="developer">5</object_slot_id><republish>false</republish></event>` +
		`</events></group></subgroups></group>` +
		`</Groups>`
	if string(out) != want {
		t.Errorf("got  %s\nwant %s", out, want)
	}
}

func TestEmptyStreamXML(t *testing.T) {
	out, err := xml.Marshal(&ra.Stream{StartTimestamp: 2, EndTimestamp: 1, Groups: ra.Groups{Groups: groupActivity(nil)}})
	if want := `<stream><start_timestamp>2</start_timestamp><end_timestamp>1</end_timestamp><groups></groups><users></users><slots></slots></stream>`; err != nil || string(out) != want {
		t.Errorf("got %s, %v", out, err)
	}
}
