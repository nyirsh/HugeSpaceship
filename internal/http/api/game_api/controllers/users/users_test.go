package users

import (
	"encoding/xml"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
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

func TestPaginatedUserListXML(t *testing.T) {
	list := newPaginatedUserList([]*lbp_xml.User{})
	out, err := xml.Marshal(&list)
	if want := `<users total="0" hint_start="0"></users>`; err != nil || string(out) != want {
		t.Errorf("got %s, %v, want %s", out, err, want)
	}

	list = newPaginatedUserList([]*lbp_xml.User{
		{XMLName: xml.Name{Local: "user"}, Type: "user"},
		{XMLName: xml.Name{Local: "user"}, Type: "user"},
	})
	out, err = xml.Marshal(&list)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.HasPrefix(s, `<users total="2" hint_start="2"><user type="user">`) || strings.Count(s, `<user type="user">`) != 2 {
		t.Errorf("got %s", s)
	}
}

func TestGetPinsHandler(t *testing.T) {
	w := httptest.NewRecorder()
	GetPinsHandler()(w, httptest.NewRequest("GET", "/get_my_pins", nil))
	if want := `{"progress":[],"awards":[],"profile_pins":[]}`; w.Code != 200 || w.Body.String() != want || w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("got %d %q %q", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
}
