package sum

// SumParallel sums nums by splitting it into parts chunks, summing each chunk
// in its own goroutine and collecting the partial sums over a channel.
func SumParallel(nums []int, parts int) int {
	size := (len(nums) + parts - 1) / parts
	sums := make(chan int, parts)

	workers := 0
	for start := 0; start < len(nums); start += size {
		chunk := nums[start:min(start+size, len(nums))]
		go func() { sums <- sum(chunk) }()
		workers++
	}

	total := 0
	for range workers {
		total += <-sums
	}
	return total
}

func sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}
