package library

import (
	"maps"
	"slices"
	"testing"
)

func TestRecent(t *testing.T) {
	titles := []string{"Dune", "Emma", "Ulysses"}
	tests := []struct {
		n    int
		want []string
	}{
		{0, []string{}},
		{2, []string{"Emma", "Ulysses"}},
		{3, []string{"Dune", "Emma", "Ulysses"}},
		{10, []string{"Dune", "Emma", "Ulysses"}},
	}
	for _, tt := range tests {
		if got := Recent(titles, tt.n); !slices.Equal(got, tt.want) {
			t.Errorf("Recent(titles, %d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestLend(t *testing.T) {
	loans := map[string]string{"Dune": "Ana", "Emma": ""}
	if err := Lend(loans, "Ulysses", "Ben"); err != nil {
		t.Errorf("lending a free book: got error %v", err)
	}
	if err := Lend(loans, "Dune", "Ben"); err == nil {
		t.Error("Dune is already lent out: want an error")
	}
	if err := Lend(loans, "Emma", "Ben"); err == nil {
		t.Error("Emma is lent out to an unknown borrower: want an error")
	}
	want := map[string]string{"Dune": "Ana", "Emma": "", "Ulysses": "Ben"}
	if !maps.Equal(loans, want) {
		t.Errorf("loans = %v, want %v", loans, want)
	}
}

func TestGiveBack(t *testing.T) {
	loans := map[string]string{"Dune": "Ana", "Emma": ""}
	if err := GiveBack(loans, "Ulysses"); err == nil {
		t.Error("Ulysses is not lent out: want an error")
	}
	for _, book := range []string{"Dune", "Emma"} {
		if err := GiveBack(loans, book); err != nil {
			t.Errorf("GiveBack(%q): got error %v", book, err)
		}
	}
	if len(loans) != 0 {
		t.Errorf("loans = %v, want it empty", loans)
	}
}

func TestLoansPerPerson(t *testing.T) {
	loans := map[string]string{"Dune": "Ana", "Emma": "Ben", "Ulysses": "Ana"}
	want := map[string]int{"Ana": 2, "Ben": 1}
	if got := LoansPerPerson(loans); !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWithout(t *testing.T) {
	for i, want := range [][]string{{"Emma", "Ulysses"}, {"Dune", "Ulysses"}, {"Dune", "Emma"}} {
		titles := []string{"Dune", "Emma", "Ulysses"}
		if got := Without(titles, i); !slices.Equal(got, want) {
			t.Errorf("Without(titles, %d) = %q, want %q", i, got, want)
		}
		if original := []string{"Dune", "Emma", "Ulysses"}; !slices.Equal(titles, original) {
			t.Errorf("Without(titles, %d) changed the caller's slice to %q", i, titles)
		}
	}
}
