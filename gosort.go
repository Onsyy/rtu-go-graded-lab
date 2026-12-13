// Emils Ozols 251RDC076
// Resources used: Claude (Anthropic AI)
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Emils"
	StudentSurname = "Ozols"
	StudentID      = "251RDC076"
)

func ChunkCount(n int) int {
	k := int(math.Ceil(math.Sqrt(float64(n))))
	if k < 4 {
		return 4
	}
	return k
}

func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end]
		start = end
	}

	return chunks
}

func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return MergeTwo(chunks[0], nil)
	}

	mid := len(chunks) / 2
	return MergeTwo(MergeAll(chunks[:mid]), MergeAll(chunks[mid:]))
}

func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait()
}

func ConcurrentSort(nums []int) []int {
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	chunks := SplitChunks(numsCopy, ChunkCount(len(numsCopy)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

func ParseNumbers(text string) ([]int, error) {
	nums := []int{}

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}

	return nums, nil
}