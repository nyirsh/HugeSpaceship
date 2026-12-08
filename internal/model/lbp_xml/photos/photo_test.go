package photos

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestPhotosXML(t *testing.T) {
	out, err := xml.Marshal(&Photos{})
	if err != nil || string(out) != "<photos></photos>" {
		t.Errorf("empty list: got %s, %v", out, err)
	}

	list := Photos{Photos: []Photo{
		{ID: 1, Author: "a", Small: "s1", Slot: PhotoSlot{Type: "user", ID: 1}},
		{ID: 2, Author: "b", Small: "s2", Slot: PhotoSlot{Type: "user", ID: 1}},
	}}
	out, err = xml.Marshal(&list)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.HasPrefix(s, `<photos><photo timestamp="0"><id>1</id><author>a</author><small>s1</small>`) ||
		strings.Count(s, "<photo ") != 2 || !strings.Contains(s, `<slot type="user"><id>1</id></slot>`) {
		t.Errorf("got %s", s)
	}
}
