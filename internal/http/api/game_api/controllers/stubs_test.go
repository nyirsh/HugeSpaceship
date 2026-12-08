package controllers

import (
	"net/http/httptest"
	"testing"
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
