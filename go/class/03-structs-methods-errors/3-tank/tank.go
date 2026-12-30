package tank

import "errors"

type Tank struct {
	Capacity int
	Level    int
}

func NewTank(capacity int) (*Tank, error) {
	if capacity <= 0 {
		return nil, errors.New("capacity must be positive")
	}
	return &Tank{capacity, 0}, nil
}

func (t *Tank) Fill(amount int) error {
	if t.Level+amount > t.Capacity {
		return errors.New("tank would overflow")
	}
	t.Level += amount
	return nil
}

func (t *Tank) Current() int {
	return t.Level
}
