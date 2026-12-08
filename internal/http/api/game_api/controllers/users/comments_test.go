package users

import (
	"encoding/xml"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
)

// The checks that answer before the database is needed
func TestCommentHandlersInvalid(t *testing.T) {
	for _, c := range []struct{ target, body string }{
		{"/postUserComment/a", "not xml"},
		{"/postUserComment/a", "<comment><message></message></comment>"},
	} {
		w := httptest.NewRecorder()
		PostUserCommentHandler()(w, httptest.NewRequest("POST", c.target, strings.NewReader(c.body)))
		if w.Code != 400 {
			t.Errorf("post %q: got %d, want 400", c.body, w.Code)
		}
	}
	for _, target := range []string{"/deleteUserComment/a", "/deleteUserComment/a?commentId=x", "/deleteUserComment/a?commentId=0"} {
		w := httptest.NewRecorder()
		DeleteUserCommentHandler()(w, httptest.NewRequest("POST", target, nil))
		if w.Code != 400 {
			t.Errorf("%s: got %d, want 400", target, w.Code)
		}
	}
	for _, target := range []string{"/rateUserComment/a?rating=1", "/rateUserComment/a?commentId=1", "/rateUserComment/a?commentId=1&rating=2"} {
		w := httptest.NewRecorder()
		RateUserCommentHandler()(w, httptest.NewRequest("POST", target, nil))
		if w.Code != 400 {
			t.Errorf("%s: got %d, want 400", target, w.Code)
		}
	}
}

func TestCommentListXML(t *testing.T) {
	list := CommentList{Total: 1, HintStart: 1, Comments: []*Comment{{
		ID: 3, Message: "hi", Timestamp: 1700000000000, NpHandle: "a", ThumbsUp: 2, YourThumb: -1,
	}}}
	got, err := xml.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	want := `<comments total="1" hint_start="1"><comment><id>3</id><message>hi</message><timestamp>1700000000000</timestamp>` +
		`<npHandle>a</npHandle><thumbsup>2</thumbsup><thumbsdown>0</thumbsdown><yourthumb>-1</yourthumb></comment></comments>`
	if string(got) != want {
		t.Errorf("got %s", got)
	}

	var posted Comment
	if err := xml.Unmarshal([]byte("<comment><message>hello there</message></comment>"), &posted); err != nil || posted.Message != "hello there" {
		t.Errorf("posted comment = %+v, %v", posted, err)
	}
}

// updateUser bodies come with either root, and both parse as a profile and as planets
func TestUpdateUserBodies(t *testing.T) {
	for _, body := range []string{
		`<updateUser><biography>hi</biography><planets>abc</planets></updateUser>`,
		`<user><biography>hi</biography><planets>abc</planets></user>`,
	} {
		var profile lbp_xml.UpdateUser
		var planets lbp_xml.PlanetUpdate
		if err := xml.Unmarshal([]byte(body), &profile); err != nil || profile.Biography != "hi" {
			t.Errorf("%s: profile %+v, %v", body, profile, err)
		}
		if err := xml.Unmarshal([]byte(body), &planets); err != nil || planets.Planets != "abc" {
			t.Errorf("%s: planets %+v, %v", body, planets, err)
		}
	}
}
