// Naim Khuduzade 251ADB072
// Resources used:
// 1. Go by Example: https://gobyexample.com/
//    Used for: goroutine synchronization with WaitGroup,
//    string trimming, and integer parsing examples.
// 2. Go Standard Library Reference: https://pkg.go.dev/std
//    Used for: sync, strings, strconv, and fmt packages.
// 3. The Go Programming Language Specification: https://go.dev/ref/spec
//    Used for: slice expressions and capacity behavior.

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Naim"
	StudentSurname = "Khuduzade"
	StudentID      = "251ADB072"
)

// Rounded-up square root of n, but never less than 4.
// Did it with a simple loop so I don't have to deal with floats.
func ChunkCount(n int) int {
	count := 4
	for count*count < n {
		count++
	}
	return count
}

// Cuts nums into k parts and keeps the order. If it doesn't divide
// evenly, the first few chunks get one extra element each.
func SplitChunks(nums []int, k int) [][]int {
	parts := make([][]int, k)
	if len(nums) == 0 {
		for idx := range parts {
			parts[idx] = []int{}
		}
		return parts
	}

	quotient, remainder := len(nums)/k, len(nums)%k
	offset := 0

	for idx := 0; idx < k; idx++ {
		length := quotient
		if idx < remainder {
			length++
		}
		upper := offset + length
		// capping the capacity with the 3rd index, otherwise an append
		// on one chunk could overwrite the start of the next one
		parts[idx] = nums[offset:upper:upper]
		offset = upper
	}

	return parts
}

// Normal merge step from merge sort. Builds a new slice,
// a and b are left as they were.
func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	leftIdx, rightIdx := 0, 0

	for leftIdx < len(a) && rightIdx < len(b) {
		if a[leftIdx] > b[rightIdx] {
			merged = append(merged, b[rightIdx])
			rightIdx++
		} else {
			merged = append(merged, a[leftIdx])
			leftIdx++
		}
	}

	// one of these is empty by now, so this just adds the leftovers
	if leftIdx < len(a) {
		merged = append(merged, a[leftIdx:]...)
	}
	if rightIdx < len(b) {
		merged = append(merged, b[rightIdx:]...)
	}

	return merged
}

// Merges chunks two at a time, round after round, until only one is left.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	queue := make([][]int, len(chunks))
	for idx, ch := range chunks {
		cp := make([]int, len(ch))
		copy(cp, ch)
		queue[idx] = cp
	}

	for len(queue) > 1 {
		var nextRound [][]int
		for idx := 0; idx < len(queue); idx += 2 {
			if idx+1 == len(queue) {
				nextRound = append(nextRound, queue[idx])
				continue
			}
			nextRound = append(nextRound, MergeTwo(queue[idx], queue[idx+1]))
		}
		queue = nextRound
	}

	return queue[0]
}

// Starts one goroutine per chunk to sort it, then waits for all of them.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var group sync.WaitGroup

	for _, item := range chunks {
		group.Add(1)
		go func(target []int) {
			defer group.Done()
			sortFn(target)
		}(item)
	}

	group.Wait()
}

// Sorts a copy, so whoever calls this still has their original slice as it was.
func ConcurrentSort(nums []int) []int {
	snapshot := make([]int, len(nums))
	copy(snapshot, nums)

	k := ChunkCount(len(snapshot))
	segments := SplitChunks(snapshot, k)
	SortChunks(segments, SortChunk)

	return MergeAll(segments)
}

// Reads one number per line and skips empty lines.
// If a line isn't a valid int, the error says which line it was.
func ParseNumbers(text string) ([]int, error) {
	parsed := []int{}
	rawLines := strings.Split(text, "\n")

	for lineNum, raw := range rawLines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}

		value, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", lineNum+1, trimmed)
		}

		parsed = append(parsed, value)
	}

	return parsed, nil
}
