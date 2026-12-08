package textfilter

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestParseList(t *testing.T) {
	list := "# a comment\nbad\n\n   \n  two words  \r\n#not this\nworse # kept as it is\n"
	got, err := ParseList(strings.NewReader(list))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"bad", "two words", "worse # kept as it is"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLoad(t *testing.T) {
	file := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(file, []byte("# list\nworse\ntwo words\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	f, err := Load([]string{"bad"}, file)
	if err != nil {
		t.Fatal(err)
	}
	if f.Size() != 3 {
		t.Errorf("got %d entries, want 3", f.Size())
	}
	if got := f.Filter("bad, worse, two words"); got != "***, *****, *** *****" {
		t.Errorf("got %q", got)
	}

	if f, err := Load([]string{"bad"}, ""); err != nil || f.Size() != 1 {
		t.Errorf("no file: got %d entries, error %v; want 1, nil", f.Size(), err)
	}
	if _, err := Load(nil, filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Error("missing file: got no error")
	}
}

func TestLive(t *testing.T) {
	var empty Live
	if got := empty.Filter("bad"); got != "bad" {
		t.Errorf("zero Live: got %q, want the text unchanged", got)
	}

	live := NewLive(New([]string{"bad"}))
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				if got := live.Filter("bad worse"); got != "*** worse" && got != "bad *****" {
					t.Errorf("got %q", got)
					return
				}
			}
		}()
	}
	for j := 0; j < 100; j++ {
		live.Store(New([]string{"worse"}))
		live.Store(New([]string{"bad"}))
	}
	wg.Wait()

	live.Store(New([]string{"worse"}))
	if got := live.Filter("bad worse"); got != "bad *****" {
		t.Errorf("after Store: got %q", got)
	}
}
