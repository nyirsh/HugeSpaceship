package slots

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
)

func TestGetDeveloperSlotHandler(t *testing.T) {
	r := httptest.NewRequest("GET", "/s/developer/1234", nil)
	r.SetPathValue("id", "1234")
	w := httptest.NewRecorder()
	GetDeveloperSlotHandler()(w, r)

	body := w.Body.String()
	if w.Code != 200 || !strings.HasPrefix(body, `<slot type="developer"><id>1234</id>`) {
		t.Errorf("got %d %s", w.Code, body)
	}
	if !strings.Contains(body, "<commentsEnabled>true</commentsEnabled>") {
		t.Errorf("comments aren't enabled: %s", body)
	}

	for _, id := range []string{"0", "-1", "abc", ""} {
		r := httptest.NewRequest("GET", "/s/developer/x", nil)
		r.SetPathValue("id", id)
		w := httptest.NewRecorder()
		GetDeveloperSlotHandler()(w, r)
		if w.Code != 400 {
			t.Errorf("id %q: got %d, want 400", id, w.Code)
		}
	}
}

func TestGetDeveloperSlotsHandler(t *testing.T) {
	w := httptest.NewRecorder()
	GetDeveloperSlotsHandler()(w, httptest.NewRequest("GET", "/slots/developer", nil))
	if want := `<slots total="0" hint_start="0"></slots>`; w.Body.String() != want {
		t.Errorf("got %s, want %s", w.Body.String(), want)
	}
}

func TestPlaySlotHandler(t *testing.T) {
	tests := []struct {
		slotType, id string
		want         int
	}{
		{"pod", "1", 400},
		{"user", "0", 400},
		{"user", "x", 400},
	}
	for _, test := range tests {
		r := httptest.NewRequest("POST", "/play/x/y", nil)
		r.SetPathValue("slotType", test.slotType)
		r.SetPathValue("id", test.id)
		w := httptest.NewRecorder()
		PlaySlotHandler()(w, r)
		if w.Code != test.want {
			t.Errorf("play/%s/%s: got %d, want %d", test.slotType, test.id, w.Code, test.want)
		}
	}
}

// The checks that answer before the database is needed
func TestScoresHandlersInvalid(t *testing.T) {
	tests := []struct{ slotType, id, scoreType string }{
		{"user", "1", "x"},
		{"moon", "1", "1"},
		{"user", "0", "1"},
	}
	for _, test := range tests {
		for name, handler := range map[string]func() http.HandlerFunc{
			"top": TopScoresHandler, "friend": FriendScoresHandler, "near": NearScoresHandler, "challenge": ChallengeScoresHandler,
		} {
			r := httptest.NewRequest("GET", "/topscores/x/y/z", nil)
			r.SetPathValue("slotType", test.slotType)
			r.SetPathValue("id", test.id)
			r.SetPathValue("type", test.scoreType)
			w := httptest.NewRecorder()
			handler()(w, r)
			if w.Code != 400 {
				t.Errorf("%s %s/%s/%s: got %d, want 400", name, test.slotType, test.id, test.scoreType, w.Code)
			}
		}
	}
}

func TestChallengeScoresHandler(t *testing.T) {
	for challenge, want := range map[string]int{"3": 200, "x": 400} {
		r := httptest.NewRequest("GET", "/topchallengescores/user/1/"+challenge+"/1", nil)
		r.SetPathValue("slotType", "user")
		r.SetPathValue("id", "1")
		r.SetPathValue("challengeId", challenge)
		r.SetPathValue("type", "1")
		w := httptest.NewRecorder()
		ChallengeScoresHandler()(w, r)
		if w.Code != want {
			t.Errorf("challenge %s: got %d, want %d", challenge, w.Code, want)
		}
		if want == 200 && w.Body.String() != `<scores yourScore="0" yourRank="0" totalNumScores="0"></scores>` {
			t.Errorf("got %s", w.Body.String())
		}
	}
}

func TestUploadedScoreValidate(t *testing.T) {
	tests := []struct {
		body     string
		wantType int
		ok       bool
	}{
		{"<playRecord><host>true</host><type>1</type><playerIds>me</playerIds><score>500</score></playRecord>", 1, true},
		{"<playRecord><type>2</type><playerIds>me,friend</playerIds><score>500</score></playRecord>", 2, true},
		{"<playRecord><type>2</type><playerIds>me</playerIds><playerIds>friend</playerIds><score>5</score></playRecord>", 2, true},
		{"<playRecord><type>7</type><playerIds>me:rival</playerIds><score>5</score></playRecord>", 2, true},
		{"<playRecord><type>1</type><playerIds>me,friend</playerIds><score>5</score></playRecord>", 0, false},
		{"<playRecord><type>1</type><playerIds>someone</playerIds><score>5</score></playRecord>", 0, false},
		{"<playRecord><type>5</type><playerIds>me</playerIds><score>5</score></playRecord>", 0, false},
		{"<playRecord><type>1</type><playerIds>me</playerIds><score>-1</score></playRecord>", 0, false},
		{"<playRecord><type>1</type><playerIds>me</playerIds><score>16000001</score></playRecord>", 0, false},
		{"<playRecord><type>4</type><playerIds>me,a,b,c,d</playerIds><score>5</score></playRecord>", 0, false},
	}
	for _, test := range tests {
		var score UploadedScore
		if err := xml.Unmarshal([]byte(test.body), &score); err != nil {
			t.Fatal(err)
		}
		got, ok := score.validate("me")
		if ok != test.ok || (ok && got != test.wantType) {
			t.Errorf("%s: got %d %v, want %d %v", test.body, got, ok, test.wantType, test.ok)
		}
	}
}

func TestScoreListXML(t *testing.T) {
	list := newScoreList("scoreboardSegment", db.ScoreboardPage{Total: 2, YourScore: 10, YourRank: 2, Scores: []db.RankedScore{
		{MainPlayer: "a", Players: []string{"a", "b"}, Score: 20, Rank: 1, Type: 2},
	}})
	out, err := xml.Marshal(&list)
	if err != nil {
		t.Fatal(err)
	}
	if want := `<scoreboardSegment yourScore="10" yourRank="2" totalNumScores="2"><playRecord><type>2</type><playerIds>a,b</playerIds><mainPlayer>a</mainPlayer><score>20</score><rank>1</rank></playRecord></scoreboardSegment>`; string(out) != want {
		t.Errorf("got %s", out)
	}
}

// Developer levels show whether comments and reviews are on as the config says
func TestDeveloperSlotFeatures(t *testing.T) {
	slot.LevelFeatures.Reviews = false
	defer func() { slot.LevelFeatures.Reviews = true }()
	s := newDeveloperSlot(1)
	if !s.CommentsEnabled || s.ReviewsEnabled {
		t.Errorf("got comments %v, reviews %v", s.CommentsEnabled, s.ReviewsEnabled)
	}
}
