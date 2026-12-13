// Nils Briska 251RDC087
// Resources used: Claude (Anthropic AI assistant) helped write and explain all functions in this file;
// lecture slides 12 "Introduction to Go" and 13 "Go basics" (Programming Languages DE0917);
// A Tour of Go (go.dev/tour); the lab description (sync.WaitGroup example, strings/strconv hints).

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Nils"
	StudentSurname = "Briska"
	StudentID      = "251RDC087"
)

// ChunkCount returns ceil(sqrt(n)), but never fewer than 4.
// Written with help from Claude: the float result is corrected with integer
// math so large perfect squares cannot be rounded the wrong way.
func ChunkCount(n int) int {
	k := int(math.Sqrt(float64(n)))
	for k*k < n {
		k++
	}
	for k > 0 && (k-1)*(k-1) >= n {
		k--
	}
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks in the original order.
// The first len(nums)%k chunks get one extra number, so the larger chunks
// come first. Chunks are sub-slices of nums (they share memory with it).
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	base, extra := len(nums)/k, len(nums)%k
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		// The third index caps capacity, so an append on one chunk cannot overwrite the next.
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into a new sorted slice.
// a and b are only read, never changed.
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
	// One slice is used up; the rest of the other is already sorted.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.
// Chunks are merged in pairs, round by round (like a tournament), so each
// number is copied about log2(k) times instead of k times.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	for len(chunks) > 1 {
		next := make([][]int, 0, (len(chunks)+1)/2)
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i]) // odd one out waits for the next round
			}
		}
		chunks = next
	}
	return MergeTwo(chunks[0], nil) // always return a new slice, never a caller's chunk
}

// SortChunks sorts every chunk in its own goroutine, all at the same time,
// and returns only after every goroutine has finished.
// Each goroutine works on a different chunk, so there is no shared write.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // before starting the goroutine
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a sorted copy of nums; nums itself is not changed.
func ConcurrentSort(nums []int) []int {
	work := make([]int, len(nums))
	copy(work, nums) // chunks are sub-slices, so sort a copy, not nums
	chunks := SplitChunks(work, ChunkCount(len(work)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line. Spaces, tabs and \r around a line
// are removed and blank lines are skipped. The first invalid line returns an
// error naming its line number (counting from 1, blank lines included).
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
