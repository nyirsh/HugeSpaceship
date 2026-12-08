package slots

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSearchSlotsHandlerTooLong(t *testing.T) {
	r := httptest.NewRequest("GET", "/slots/search?pageStart=1&pageSize=10&query="+strings.Repeat("a", maxSearchLength+1), nil)
	w := httptest.NewRecorder()
	SearchSlotsHandler()(w, r)
	if w.Code != 400 {
		t.Errorf("got %d, want 400", w.Code)
	}
}
