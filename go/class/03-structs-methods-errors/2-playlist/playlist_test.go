package playlist

import "testing"

func TestAddAndCount(t *testing.T) {
	var p Playlist
	p.Add("one")
	p.Add("two")
	if got := p.Count(); got != 2 {
		t.Errorf("Count() = %d after two Adds, want 2", got)
	}
}

func TestRemoveLast(t *testing.T) {
	var p Playlist
	p.Add("one")
	p.Add("two")
	for _, want := range []string{"two", "one"} {
		got, err := p.RemoveLast()
		if err != nil || got != want {
			t.Fatalf("RemoveLast() = %q, %v, want %q, nil", got, err, want)
		}
	}
	if got := p.Count(); got != 0 {
		t.Errorf("Count() = %d after removing everything, want 0", got)
	}
}

func TestRemoveLastEmpty(t *testing.T) {
	var p Playlist
	if _, err := p.RemoveLast(); err == nil {
		t.Error("RemoveLast() on an empty playlist: want an error")
	}
}
