package users

import (
	"encoding/xml"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
)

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
