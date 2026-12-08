package reviews

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
)

func TestReviewXML(t *testing.T) {
	deleted := "level_author"
	list := newReviewList([]db.Review{
		{ID: 7, LevelID: 2, Reviewer: "someone", Message: "Fun", Labels: []string{"LABEL_Fun", "LABEL_Short"},
			PostedMs: 1700000000000, Thumb: 1, ThumbsUp: 3, ThumbsDown: 1, YourThumb: -1},
		{ID: 8, LevelID: 2, Reviewer: "other", DeletedBy: &deleted},
	}, 1)
	out, err := xml.Marshal(&list)
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{
		`<reviews hint_start="3"><review><id>7</id><slot_id type="user">2</slot_id><reviewer>someone</reviewer>`,
		`<timestamp>1700000000000</timestamp><labels>LABEL_Fun,LABEL_Short</labels><deleted>false</deleted>`,
		`<deleted_by>none</deleted_by><text>Fun</text><thumb>1</thumb><thumbsup>3</thumbsup><thumbsdown>1</thumbsdown><yourthumb>-1</yourthumb>`,
		`<deleted>true</deleted><deleted_by>level_author</deleted_by>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}

	empty, _ := xml.Marshal(&ReviewList{Reviews: []*slot.Review{}})
	if string(empty) != `<reviews hint_start="0"></reviews>` {
		t.Errorf("empty list = %s", empty)
	}
}

func TestYourReviewXML(t *testing.T) {
	level := slot.Slot{YourReview: &slot.YourReview{Review: *NewReview(db.Review{ID: 1, LevelID: 2, Message: "Mine"})}}
	out, err := xml.Marshal(&level)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `<yourReview><id>1</id><slot_id type="user">2</slot_id>`) {
		t.Errorf("no yourReview in %s", out)
	}
	if out, _ := xml.Marshal(&slot.Slot{}); strings.Contains(string(out), "yourReview") {
		t.Errorf("yourReview without a review in %s", out)
	}
}

func TestReadReview(t *testing.T) {
	body := `<review><slot_id type="user">2</slot_id><labels>LABEL_Fun</labels><text>Great level</text><thumb>-1</thumb></review>`
	w := httptest.NewRecorder()
	review, ok := readReview(w, httptest.NewRequest(http.MethodPost, "/postReview/user/2", strings.NewReader(body)))
	if !ok || review.Text != "Great level" || review.Labels != "LABEL_Fun" || review.Thumb != -1 {
		t.Errorf("readReview = %+v, %v", review, ok)
	}

	w = httptest.NewRecorder()
	if _, ok := readReview(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`<review><thumb>5</thumb></review>`))); ok || w.Code != http.StatusBadRequest {
		t.Errorf("thumb 5 accepted: %v, %d", ok, w.Code)
	}
}

func TestReviewRoutesInvalid(t *testing.T) {
	slot.LevelFeatures.Reviews = false
	defer func() { slot.LevelFeatures.Reviews = true }()
	w := httptest.NewRecorder()
	PostReviewHandler()(w, httptest.NewRequest(http.MethodPost, "/postReview/user/2", strings.NewReader("<review/>")))
	if w.Code != http.StatusForbidden {
		t.Errorf("postReview with reviews off = %d", w.Code)
	}

	slot.LevelFeatures.Reviews = true
	for name, h := range map[string]http.HandlerFunc{"post": PostReviewHandler(), "rate": RateReviewHandler(), "delete": DeleteReviewHandler()} {
		r := httptest.NewRequest(http.MethodPost, "/x?rating=1", strings.NewReader("<review/>"))
		r.SetPathValue("slotType", "developer")
		r.SetPathValue("id", "2")
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s on a developer level = %d", name, w.Code)
		}
	}

	r := httptest.NewRequest(http.MethodGet, "/reviewsFor/developer/2", nil)
	r.SetPathValue("slotType", "developer")
	r.SetPathValue("id", "2")
	w = httptest.NewRecorder()
	ReviewsForHandler()(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<reviews") {
		t.Errorf("reviewsFor developer = %d %s", w.Code, w.Body)
	}
}
