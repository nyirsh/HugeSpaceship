package slots

import (
	"net/http/httptest"
	"testing"
)

func TestPlayerStreamHandler(t *testing.T) {
	w := httptest.NewRecorder()
	PlayerStreamHandler()(w, httptest.NewRequest("GET", "/stream/user2/a?timestamp=1", nil))
	if w.Code != 204 || w.Body.Len() != 0 {
		t.Errorf("got %d %q, want an empty 204", w.Code, w.Body.String())
	}
}
