package slots

import (
	"encoding/xml"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
)

func TestRequestedSlotIDs(t *testing.T) {
	r := httptest.NewRequest("GET", "/slotList?s=1&s=0&s=x&s=-2&s=7&s=1", nil)
	if got, want := requestedSlotIDs(r), []uint64{1, 7}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	var query []string
	for i := 1; i <= maxSlotsPerRequest+10; i++ {
		query = append(query, fmt.Sprintf("s=%d", i))
	}
	r = httptest.NewRequest("GET", "/slotList?"+strings.Join(query, "&"), nil)
	if got := requestedSlotIDs(r); len(got) != maxSlotsPerRequest {
		t.Errorf("got %d IDs, want %d", len(got), maxSlotsPerRequest)
	}
}

func TestSlotListPageXML(t *testing.T) {
	list := newSlotListPage([]any{})
	out, err := xml.Marshal(&list)
	if want := `<slots total="0" hint_start="0"></slots>`; err != nil || string(out) != want {
		t.Errorf("got %s, %v, want %s", out, err, want)
	}

	list = newSlotListPage([]any{slot.Slot{Type: "user", ID: 1}, newDeveloperSlot(250)})
	out, err = xml.Marshal(&list)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.HasPrefix(s, `<slots total="2" hint_start="0"><slot type="user"><id>1</id>`) ||
		!strings.HasSuffix(s, `<slot type="developer"><id>250</id><playerCount>0</playerCount><commentCount>0</commentCount><photoCount>0</photoCount><reviewCount>0</reviewCount><commentsEnabled>true</commentsEnabled><reviewsEnabled>true</reviewsEnabled></slot></slots>`) {
		t.Errorf("got %s", s)
	}
}

// The checks that answer before the database is needed
func TestLikeLevelsHandlerInvalid(t *testing.T) {
	for _, id := range []string{"x", "0", "&pageStart=1"} {
		r := httptest.NewRequest("GET", "/slots/like/user/x", nil)
		r.SetPathValue("slotType", "user")
		r.SetPathValue("id", id)
		w := httptest.NewRecorder()
		LikeLevelsHandler()(w, r)
		if w.Code != 400 {
			t.Errorf("id %q: got %d, want 400", id, w.Code)
		}
	}
}
