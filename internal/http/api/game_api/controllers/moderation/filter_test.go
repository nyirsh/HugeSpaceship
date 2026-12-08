package moderation

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/textfilter"
)

func TestFilterHandler(t *testing.T) {
	handler := FilterHandler(textfilter.NewLive(textfilter.New([]string{"bad"})))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/filter", strings.NewReader("a bad level"))
	r.ContentLength = -1 // as with a chunked body, which the stub answered with nothing
	handler(w, r)
	if w.Code != 200 || w.Body.String() != "a *** level" {
		t.Errorf("got %d %q, want 200 %q", w.Code, w.Body.String(), "a *** level")
	}

	w = httptest.NewRecorder()
	handler(w, httptest.NewRequest("POST", "/filter", strings.NewReader(strings.Repeat("a", maxFilterTextSize+1))))
	if w.Code != 413 {
		t.Errorf("oversized text: got %d, want 413", w.Code)
	}
}
