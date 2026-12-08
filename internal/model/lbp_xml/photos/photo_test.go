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

func TestUploadPhotoSubjects(t *testing.T) {
	body := `<photo timestamp="1765230000"><small>s</small><medium>m</medium><large>l</large><plan>p</plan>` +
		`<slot type="user"><id>3</id></slot><subjects>` +
		`<subject><npHandle>someone</npHandle><displayName>someone</displayName><bounds>-0.5,0.25,0.1,-0.75</bounds></subject>` +
		`<subject><displayName>guest</displayName><bounds>0,0,1,1</bounds></subject>` +
		`</subjects></photo>`
	var photo UploadPhoto
	if err := xml.Unmarshal([]byte(body), &photo); err != nil {
		t.Fatal(err)
	}
	if photo.Timestamp != 1765230000 || len(photo.Subjects.Subjects) != 2 ||
		photo.Subjects.Subjects[0].NpHandle.Username != "someone" || photo.Subjects.Subjects[1].DisplayName != "guest" {
		t.Fatalf("got %+v", photo)
	}
	x1, y1, x2, y2, err := PhotoSubjectBounds(photo.Subjects.Subjects[0].Bounds).GetBounds()
	if err != nil || FormatBounds(float32(x1), float32(y1), float32(x2), float32(y2)) != "-0.5,0.25,0.1,-0.75" {
		t.Errorf("bounds: %v %v %v %v %v", x1, y1, x2, y2, err)
	}
	if _, _, _, _, err := PhotoSubjectBounds("1,2").GetBounds(); err == nil {
		t.Error("short bounds: want an error")
	}
}

func TestPhotoSubjectsXML(t *testing.T) {
	photo := Photo{ID: 1, Timestamp: 5, Subjects: PhotoSubjects{Subjects: []PhotoSubject{
		{DisplayName: "guest", Bounds: "0,0,1,1"},
	}}}
	out, err := xml.Marshal(&photo)
	if err != nil {
		t.Fatal(err)
	}
	if want := `<subjects><subject><npHandle></npHandle><displayName>guest</displayName><bounds>0,0,1,1</bounds></subject></subjects>`; !strings.Contains(string(out), want) {
		t.Errorf("got %s", out)
	}
}
