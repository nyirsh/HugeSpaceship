package controllers

import (
	"net/http/httptest"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

func TestEmptyListHandler(t *testing.T) {
	w := httptest.NewRecorder()
	EmptyListHandler("favouriteSlots")(w, httptest.NewRequest("GET", "/favouriteSlots/someone", nil))

	want := `<favouriteSlots total="0" hint_start="0"></favouriteSlots>`
	if w.Code != 200 || w.Body.String() != want {
		t.Errorf("got %d %q, want 200 %q", w.Code, w.Body.String(), want)
	}
}

func TestTelemetryConfigHandler(t *testing.T) {
	w := httptest.NewRecorder()
	TelemetryConfigHandler()(w, httptest.NewRequest("GET", "/t_conf", nil))

	if w.Code != 200 || w.Body.String() != "<t_enable>false</t_enable>" {
		t.Errorf("got %d %q", w.Code, w.Body.String())
	}
}

func TestAnnounceHandler(t *testing.T) {
	for _, text := range []string{"", "Welcome!\nServer maintenance on Friday."} {
		w := httptest.NewRecorder()
		AnnounceHandler(utils.NewLive(text))(w, httptest.NewRequest("GET", "/announce", nil))
		if w.Code != 200 || w.Body.String() != text {
			t.Errorf("got %d %q, want 200 %q", w.Code, w.Body.String(), text)
		}
	}
}
