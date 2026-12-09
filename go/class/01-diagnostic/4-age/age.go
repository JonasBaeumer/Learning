package age

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrEmpty = errors.New("Empty")

// RangeError reports an age outside 0..150.
type RangeError struct {
	Age int
}

func (e *RangeError) Error() string {
	return fmt.Sprintf("This age is out of range %d", e.Age)
}

// ParseAge parses s as an age between 0 and 150.
func ParseAge(s string) (int, error) {
	if len(s) == 0 {
		return 0, ErrEmpty
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("Error %w", err)
	}
	if n < 0 || n > 150 {
		return 0, &RangeError{n}
	}
	return n, nil
}
