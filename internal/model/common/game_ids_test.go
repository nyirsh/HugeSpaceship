package common

import "testing"

func TestLBPVTitleIDs(t *testing.T) {
	titleIDs := []string{
		"PCSC00013", // Japan
		"PCSA00017", // North America
		"PCSD00006", // Asia
		"PCSF00021", // Europe
		"PCSF00516", // Europe, Marvel Super Hero Edition
		"PCSA00549", // North America, Marvel Super Hero Edition
	}

	for _, titleID := range titleIDs {
		game, exists := GameIDs[titleID]
		if !exists {
			t.Errorf("%s is not a known title ID", titleID)
			continue
		}
		if game != LBPV {
			t.Errorf("%s maps to %s, expected %s", titleID, game, LBPV)
		}
	}
}
