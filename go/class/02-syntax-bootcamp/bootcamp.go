package bootcamp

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
	panic("TODO")
}

// Reverse returns s backwards. ASCII input only.
func Reverse(s string) string {
	panic("TODO")
}

// FirstLong returns the first word longer than n, or an error if none is.
func FirstLong(words []string, n int) (string, error) {
	panic("TODO")
}
