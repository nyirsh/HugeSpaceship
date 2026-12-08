package slots

import (
	"net/http/httptest"
	"strings"
	"testing"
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
		{"user", "1", 200},
		{"developer", "5", 200},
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

func TestTopScoresHandler(t *testing.T) {
	tests := []struct {
		slotType, id, players string
		want                  int
	}{
		{"user", "1", "1", 200},
		{"developer", "12", "4", 200},
		{"user", "1", "7", 200},
		{"user", "1", "0", 200},
		{"user", "1", "x", 400},
		{"moon", "1", "1", 400},
		{"user", "0", "1", 400},
	}
	for _, test := range tests {
		r := httptest.NewRequest("GET", "/topscores/x/y/z", nil)
		r.SetPathValue("slotType", test.slotType)
		r.SetPathValue("id", test.id)
		r.SetPathValue("type", test.players)
		w := httptest.NewRecorder()
		TopScoresHandler()(w, r)
		if w.Code != test.want {
			t.Errorf("topscores/%s/%s/%s: got %d, want %d", test.slotType, test.id, test.players, w.Code, test.want)
		}
		if test.want == 200 {
			if want := `<scores yourScore="0" yourRank="0" totalNumScores="0"></scores>`; w.Body.String() != want {
				t.Errorf("got %s, want %s", w.Body.String(), want)
			}
		}
	}
}
