package sum

// SumParallel sums nums by splitting it into parts chunks, summing each chunk
// in its own goroutine and collecting the partial sums over a channel.
func SumParallel(nums []int, parts int) int {
	// Idea: create slices of the nums list of the parts size and hand each of them off to a go goroutine
	// For slice from nums:
	// goroutine (SUM)
	// Collect all parts from channel and add them to int number
	// formulas for rounding with intergers (a + b - 1) / b -> a / b rounded up
	// to not overslice: min(end, len(nums))
	a := len(nums)
	b := parts
	stepSize := (a + b - 1) / b

	// declare the channel
	sums := make(chan int)
	finalValue := 0
	counter := 0
	// loop over, create slices, send to channel
	for i := 0; i < a; i += stepSize {

		start := i
		end := min((i + stepSize), len(nums))
		valueSlice := nums[start:end]
		go func(slice []int) {
			total := 0
			for _, v := range slice {
				total += v
			}
			sums <- total
		}(valueSlice)
		counter += 1
	}
	for range counter {
		finalValue += <-sums
	}
	return finalValue
}
