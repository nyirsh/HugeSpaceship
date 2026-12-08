package db

import "testing"

func TestPinValues(t *testing.T) {
	values, err := Pins{Progress: []int64{1, 5, 2, 3}, Awards: []int64{1, 2, 3, 1}}.pinValues()
	if err != nil || len(values) != 3 || values[1] != 5 || values[2] != 3 || values[3] != 1 {
		t.Errorf("got %v, %v", values, err)
	}
	if _, err := (Pins{Progress: []int64{1}}).pinValues(); err != ErrInvalidPins {
		t.Errorf("odd list: got %v", err)
	}
}
