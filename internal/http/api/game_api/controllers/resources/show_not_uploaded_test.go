package resources

import (
	"encoding/xml"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
)

// showNotUploaded's answer, which the game reads to know what to upload
func TestNotUploadedXML(t *testing.T) {
	for _, c := range []struct {
		missing []string
		want    string
	}{
		{[]string{"aa", "bb"}, `<resources><resource>aa</resource><resource>bb</resource></resources>`},
		{nil, `<resources></resources>`},
	} {
		got, err := xml.Marshal(&lbp_xml.Resources{Resources: c.missing})
		if err != nil || string(got) != c.want {
			t.Errorf("got %s, %v, want %s", got, err, c.want)
		}
	}
}
