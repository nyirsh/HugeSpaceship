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

func TestPlayDeveloperSlotHandler(t *testing.T) {
	r := httptest.NewRequest("POST", "/play/developer/5", nil)
	r.SetPathValue("id", "5")
	w := httptest.NewRecorder()
	PlayDeveloperSlotHandler()(w, r)
	if w.Code != 200 {
		t.Errorf("got %d, want 200", w.Code)
	}
}
