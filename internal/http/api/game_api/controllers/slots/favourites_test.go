package slots

import (
	"encoding/xml"
	"net/http/httptest"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
)

func TestSlotListChangeHandlerInvalid(t *testing.T) {
	for _, test := range []struct{ slotType, id string }{{"moon", "1"}, {"user", "0"}, {"user", "x"}} {
		r := httptest.NewRequest("POST", "/lolcatftw/add/x/y", nil)
		r.SetPathValue("slotType", test.slotType)
		r.SetPathValue("id", test.id)
		w := httptest.NewRecorder()
		QueueSlotHandler()(w, r)
		if w.Code != 400 {
			t.Errorf("%s/%s: got %d, want 400", test.slotType, test.id, w.Code)
		}
	}
}

// Developer levels have no row to list: acknowledged without touching the database
func TestSlotListChangeHandlerDeveloper(t *testing.T) {
	r := httptest.NewRequest("POST", "/favourite/slot/developer/12", nil)
	r.SetPathValue("slotType", "developer")
	r.SetPathValue("id", "12")
	w := httptest.NewRecorder()
	HeartSlotHandler()(w, r)
	if w.Code != 200 {
		t.Errorf("got %d, want 200", w.Code)
	}
}

func TestPlayerSlotListRoot(t *testing.T) {
	out, err := xml.Marshal(&PlayerSlotList{XMLName: xml.Name{Local: "favouriteSlots"}, Total: 1, HintStart: 1,
		Slots: []slot.SearchSlot{{Type: "user", ID: "3"}}})
	if err != nil {
		t.Fatal(err)
	}
	if want := `<favouriteSlots total="1" hint_start="1"><slot type="user"><id>3</id>`; string(out[:len(want)]) != want {
		t.Errorf("got %s", out)
	}
}
