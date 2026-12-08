package users

import (
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestRequestedUsernames(t *testing.T) {
	r := httptest.NewRequest("GET", "/users?u=alice&u=&u=bob&u=alice", nil)
	if got, want := requestedUsernames(r), []string{"alice", "bob"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	if got := requestedUsernames(httptest.NewRequest("GET", "/users", nil)); len(got) != 0 {
		t.Errorf("got %v, want none", got)
	}

	var query []string
	for i := 0; i < maxUsersPerRequest+10; i++ {
		query = append(query, fmt.Sprintf("u=p%d", i))
	}
	r = httptest.NewRequest("GET", "/users?"+strings.Join(query, "&"), nil)
	if got := requestedUsernames(r); len(got) != maxUsersPerRequest {
		t.Errorf("got %d names, want %d", len(got), maxUsersPerRequest)
	}
}

func TestUpdatePinsHandler(t *testing.T) {
	pins := `{"profile_pins":[1,2,3],"progress":[]}`
	w := httptest.NewRecorder()
	UpdatePinsHandler()(w, httptest.NewRequest("POST", "/update_my_pins", strings.NewReader(pins)))
	if w.Code != 200 || w.Body.String() != pins || w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("got %d %q %q", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}

	w = httptest.NewRecorder()
	UpdatePinsHandler()(w, httptest.NewRequest("POST", "/update_my_pins", strings.NewReader("{")))
	if w.Code != 400 {
		t.Errorf("invalid JSON: got %d, want 400", w.Code)
	}

	big := `{"a":"` + strings.Repeat("x", maxPinsSize) + `"}`
	w = httptest.NewRecorder()
	UpdatePinsHandler()(w, httptest.NewRequest("POST", "/update_my_pins", strings.NewReader(big)))
	if w.Code != 413 {
		t.Errorf("too large: got %d, want 413", w.Code)
	}
}
