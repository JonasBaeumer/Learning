package track

import "testing"

func TestTrack(t *testing.T) {
	tests := []struct {
		track   Track
		minutes int
		long    bool
	}{
		{Track{Title: "Short", Seconds: 125}, 2, false},
		{Track{Title: "Limit", Seconds: 300}, 5, false},
		{Track{Title: "Long", Seconds: 301}, 5, true},
	}
	for _, tt := range tests {
		if got := tt.track.Minutes(); got != tt.minutes {
			t.Errorf("%s: Minutes() = %d, want %d", tt.track.Title, got, tt.minutes)
		}
		if got := tt.track.IsLong(); got != tt.long {
			t.Errorf("%s: IsLong() = %t, want %t", tt.track.Title, got, tt.long)
		}
	}
}
