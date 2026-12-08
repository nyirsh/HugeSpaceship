package comments

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
)

// The checks that answer before the database is needed
func TestCommentHandlersInvalid(t *testing.T) {
	check := func(name string, h http.HandlerFunc, r *http.Request) {
		t.Helper()
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != 400 {
			t.Errorf("%s: got %d, want 400", name, w.Code)
		}
	}
	level := func(method, target, slotType, id, body string) *http.Request {
		r := httptest.NewRequest(method, target, strings.NewReader(body))
		r.SetPathValue("slotType", slotType)
		r.SetPathValue("id", id)
		return r.WithContext(context.WithValue(r.Context(), "domain", uint(1)))
	}

	check("post not xml", PostUserCommentHandler(), httptest.NewRequest("POST", "/postUserComment/a", strings.NewReader("not xml")))
	check("post empty", PostUserCommentHandler(), httptest.NewRequest("POST", "/postUserComment/a", strings.NewReader("<comment><message></message></comment>")))
	for _, target := range []string{"/deleteUserComment/a", "/deleteUserComment/a?commentId=x", "/deleteUserComment/a?commentId=0"} {
		check(target, DeleteUserCommentHandler(), httptest.NewRequest("POST", target, nil))
	}
	for _, target := range []string{"/rate?rating=1", "/rate?commentId=1", "/rate?commentId=1&rating=2"} {
		check(target, RateUserCommentHandler(), httptest.NewRequest("POST", target, nil))
		check(target, RateLevelCommentHandler(), httptest.NewRequest("POST", target, nil))
	}

	check("level list, bad type", LevelCommentsHandler(), level("GET", "/comments/moon/1", "moon", "1", ""))
	check("level list, bad id", LevelCommentsHandler(), level("GET", "/comments/user/0", "user", "0", ""))
	check("level post, bad id", PostLevelCommentHandler(), level("POST", "/postComment/user/x", "user", "x", "<comment><message>hi</message></comment>"))
	check("level post, empty", PostLevelCommentHandler(), level("POST", "/postComment/user/1", "user", "1", "<comment/>"))
	check("level delete, no id", DeleteLevelCommentHandler(), level("POST", "/deleteComment/user/1", "user", "1", ""))
}

func TestLevelRef(t *testing.T) {
	r := httptest.NewRequest("GET", "/comments/developer/250", nil)
	r.SetPathValue("slotType", "developer")
	r.SetPathValue("id", "250")
	r = r.WithContext(context.WithValue(r.Context(), "domain", uint(1)))
	if got, ok := levelRef(r); !ok || got != (db.LevelRef{Domain: 1, Type: "developer", ID: 250}) {
		t.Errorf("got %+v, %v", got, ok)
	}
}

func TestCommentListXML(t *testing.T) {
	list := newCommentList([]db.Comment{{ID: 3, Author: "a", Message: "hi", PostedMs: 1700000000000, ThumbsUp: 2, YourThumb: -1}})
	got, err := xml.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	want := `<comments><comment><id>3</id><message>hi</message><timestamp>1700000000000</timestamp>` +
		`<npHandle>a</npHandle><thumbsup>2</thumbsup><thumbsdown>0</thumbsdown><yourthumb>-1</yourthumb></comment></comments>`
	if string(got) != want {
		t.Errorf("got %s", got)
	}
	if got, _ := xml.Marshal(newCommentList(nil)); string(got) != "<comments></comments>" {
		t.Errorf("empty list: got %s", got)
	}
}

// With level comments turned off in the config, posting one is refused
func TestPostLevelCommentDisabled(t *testing.T) {
	slot.LevelFeatures.Comments = false
	defer func() { slot.LevelFeatures.Comments = true }()
	r := httptest.NewRequest("POST", "/postComment/user/1", strings.NewReader("<comment><message>hi</message></comment>"))
	r.SetPathValue("slotType", "user")
	r.SetPathValue("id", "1")
	w := httptest.NewRecorder()
	PostLevelCommentHandler()(w, r)
	if w.Code != 403 {
		t.Errorf("got %d, want 403", w.Code)
	}
}
