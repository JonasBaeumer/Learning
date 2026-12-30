package tank

import "testing"

func TestNewTankInvalid(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		if _, err := NewTank(capacity); err == nil {
			t.Errorf("NewTank(%d): want an error", capacity)
		}
	}
}

func TestFill(t *testing.T) {
	tank, err := NewTank(10)
	if err != nil {
		t.Fatalf("NewTank(10): unexpected error %v", err)
	}
	for _, amount := range []int{4, 6} {
		if err := tank.Fill(amount); err != nil {
			t.Fatalf("Fill(%d): unexpected error %v", amount, err)
		}
	}
	if got := tank.Current(); got != 10 {
		t.Errorf("Current() = %d, want 10", got)
	}
	if err := tank.Fill(1); err == nil {
		t.Error("Fill(1) on a full tank: want an error")
	}
	if got := tank.Current(); got != 10 {
		t.Errorf("Current() = %d after a failed Fill, want 10", got)
	}
}
