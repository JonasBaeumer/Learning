package bootcamp

import (
	"reflect"
	"testing"
)

func TestCountWords(t *testing.T) {
	got := CountWords([]string{"a", "b", "a"})
	want := map[string]int{"a": 2, "b": 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEvens(t *testing.T) {
	got := Evens([]int{1, 2, 3, 4})
	want := []int{2, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMinMax(t *testing.T) {
	lo, hi := MinMax([]int{3, 1, 9})
	if lo != 1 || hi != 9 {
		t.Errorf("got %d, %d, want 1, 9", lo, hi)
	}
	lo, hi = MinMax([]int{-5})
	if lo != -5 || hi != -5 {
		t.Errorf("single element: got %d, %d, want -5, -5", lo, hi)
	}
}

func TestReverse(t *testing.T) {
	for in, want := range map[string]string{"hello": "olleh", "": "", "ab": "ba"} {
		if got := Reverse(in); got != want {
			t.Errorf("Reverse(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFirstLong(t *testing.T) {
	got, err := FirstLong([]string{"go", "rust", "python"}, 3)
	if err != nil || got != "rust" {
		t.Errorf("got %q, %v, want \"rust\", nil", got, err)
	}
	if _, err := FirstLong([]string{"a"}, 3); err == nil {
		t.Error("want an error when no word is long enough")
	}
}
