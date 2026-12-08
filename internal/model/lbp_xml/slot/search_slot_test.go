package slot

import (
	"encoding/xml"
	"strings"
	"testing"
)

// The Vita reads these from each level in a list
func TestSearchSlotVitaFields(t *testing.T) {
	out, err := xml.Marshal(&SearchSlot{Type: "user", ID: "1", FirstPublished: 1765230000000, YourDPadRating: -1, PhotoCount: 2})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<firstPublished>1765230000000</firstPublished>", "<lastUpdated>0</lastUpdated>",
		"<commentCount>0</commentCount>", "<reviewCount>0</reviewCount>", "<photoCount>2</photoCount>",
		"<authorPhotoCount>0</authorPhotoCount>", "<yourRating>0</yourRating>",
		"<yourDPadRating>-1</yourDPadRating>", "<yourlbp2PlayCount>0</yourlbp2PlayCount>",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %s", want)
		}
	}
}
