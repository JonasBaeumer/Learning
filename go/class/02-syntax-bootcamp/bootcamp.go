package bootcamp

import (
	"errors"
	"math"
	"slices"
)

// CountWords returns how often each word appears.
func CountWords(words []string) map[string]int {
	wordCount := map[string]int{}

	for _, word := range words {
		wordCount[word]++
	}
	return wordCount
}

// Evens returns the even numbers of nums, in order.
func Evens(nums []int) []int {
	evenNumbers := []int{}
	for _, number := range nums {
		if number%2 == 0 {
			evenNumbers = append(evenNumbers, number)
		}
	}
	return evenNumbers
}

// MinMax returns the smallest and largest value. nums is never empty.
func MinMax(nums []int) (int, int) {
	// Edge case: nums could contain only one element
	if len(nums) == 1 {
		return nums[0], nums[0]
	}

	min := math.MaxInt
	max := math.MinInt

	for _, number := range nums {
		if number < min {
			min = number
		}
		if number > max {
			max = number
		}
	}
	return min, max
}

// Reverse returns s backwards. ASCII input only.
func Reverse(s string) string {
	b := []byte(s)
	slices.Reverse(b)
	return string(b)
}

// FirstLong returns the first word longer than n, or an error if none is.
func FirstLong(words []string, n int) (string, error) {
	for _, word := range words {
		if len(word) > n {
			return word, nil
		}
	}
	return "", errors.New("no word larger than this could be found")
}
