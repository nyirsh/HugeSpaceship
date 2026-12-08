package lbp_xml

import (
	"encoding/xml"
	"strings"
	"testing"
)

// The Vita reads these counts by their camelCase names
func TestUserCountNames(t *testing.T) {
	out, err := xml.Marshal(&User{XMLName: xml.Name{Local: "user"}, FavouriteSlotCount: 1, FavouriteUserCount: 2, QueuedLevelCount: 3})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<favouriteSlotCount>1</favouriteSlotCount>", "<favouriteUserCount>2</favouriteUserCount>", "<lolcatftwCount>3</lolcatftwCount>"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
}
