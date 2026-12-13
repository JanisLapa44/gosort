// Nils Briska 251RDC087
// Resources used: Claude Code CLI (Anthropic AI assistant) helped write and explain all functions in this file;
// Transcript of conversation:
// Go assignment Q&A - conversation transcript
// Date: 2026-12-13

// ======================================================================
// Q1: im doing an assignment in the go language, help me answer some questions so it can help me finish the assignment, How do I find the square root and round it up in Go?
// ======================================================================

// Use math.Sqrt for the square root and math.Ceil to round it up. Both are in the standard math package.

//     package main

//     import (
//         "fmt"
//         "math"
//     )

//     func main() {
//         n := 10
//         r := math.Ceil(math.Sqrt(float64(n))) // sqrt(10) = 3.162..., rounded up = 4
//         fmt.Println(r)      // 4 (still a float64)
//         fmt.Println(int(r)) // 4 as an int
//     }

// Why it's written this way:
// - math.Sqrt only accepts a float64. If your number is an int, convert it first with float64(n). Go never converts number types for you, so leaving this out is a compile error.
// - math.Ceil rounds up to the next whole number, but it still returns a float64. Wrap it in int(...) if you need an integer.
// - If a perfect square comes out as something like 4.0000000001 because of floating-point error, Ceil will push it up to 5. This is rare for small numbers but can happen with very large ones. If your assignment needs exact integer results, check it with r*r >= n using ints.
// - A negative input makes math.Sqrt return NaN, so check for that if your inputs can be negative.

// Other rounding functions: math.Floor rounds down, math.Round rounds to the nearest whole number, and math.Trunc drops the decimal part.

// ======================================================================
// Q2: How do I create a slice of slices ([][]int) with exactly k entries?
// ======================================================================

// Use make with length k:

//     groups := make([][]int, k)

// This gives you exactly k entries, groups[0] through groups[k-1]. Each one starts as a nil slice of length 0.

// What you can do with it:
// - append works on a nil slice, so you can add to an entry right away with no extra setup:
//       groups[2] = append(groups[2], 7)
// - Indexing into an entry before anything has been added to it will panic, because it's still empty. For example, groups[2][0] = 5 panics while groups[2] has length 0.

// If each entry needs a fixed size too (a grid):

//     grid := make([][]int, k)
//     for i := range grid {
//         grid[i] = make([]int, m) // m zeros in each row
//     }
//     grid[1][3] = 5 // safe now

// A common mix-up: make([][]int, 0, k) has length 0 and only reserves room for k. Indexing it panics, so you'd have to append each entry. Use that form only when you'll build the entries up one at a time.

// You don't need to import anything for this. Bucketing values with groups[i%k] = append(groups[i%k], v) is one common way to use it.

// ======================================================================
// Q3: Does nums[a:b] copy the numbers or point to the same memory?
// ======================================================================

// It points to the same memory. A slice is a small view of an underlying array: a pointer, a length and a capacity. nums[a:b] makes a new view of that same array and copies none of the numbers.

//     nums := []int{1, 2, 3, 4, 5}
//     part := nums[1:3] // [2 3]
//     part[0] = 99
//     fmt.Println(nums) // [1 99 3 4 5]  <- original changed too

// The trap: append on a subslice. If the subslice still has spare capacity, append writes into the original array:

//     nums := []int{1, 2, 3, 4, 5}
//     part := nums[1:3]       // len 2, cap 4
//     part = append(part, 100)
//     fmt.Println(nums)       // [1 2 3 100 5]  <- nums[3] got overwritten

// You can block this with a full slice expression, which caps the capacity. Then append has to allocate a new array:

//     part := nums[1:3:3] // len 2, cap 2

// When you need a real copy:

//     c := slices.Clone(nums[a:b]) // Go 1.21+, import "slices"

// or the older way:

//     c := make([]int, b-a)
//     copy(c, nums[a:b])

// What this means for your assignment: if you split nums into chunks and store them, for example in your [][]int, all the chunks share nums. That's fine and fast as long as nothing changes nums or appends to a chunk afterwards. If either can happen, clone each chunk.

// ======================================================================
// Q4: How do I make a real copy of a slice?
// ======================================================================

// There are three ways. All of them give you a new underlying array, so changing the copy never touches the original.

// 1. slices.Clone (Go 1.21+, the cleanest):

//     import "slices"

//     c := slices.Clone(nums)

// 2. make + copy (works on any Go version):

//     c := make([]int, len(nums))
//     copy(c, nums)

//    copy only fills as many elements as the shorter of the two slices. If you write var c []int and then copy(c, nums), it copies 0 elements without any error. That's why you size c with make first.

// 3. append onto an empty slice:

//     c := append([]int(nil), nums...)

// Watch out with [][]int: all three make a shallow copy. The outer slice is new, but each inner slice still shares memory with the original. To get a full copy, clone each row:

//     deep := make([][]int, len(groups))
//     for i, g := range groups {
//         deep[i] = slices.Clone(g)
//     }

// Small difference: slices.Clone and the append version return nil when the input is nil. make + copy always gives you an empty, non-nil slice. This only matters if your code checks c == nil.

// If you're on Go 1.21 or newer, use slices.Clone. You can check your version with go version.

// ======================================================================
// Q5: How do I add elements to a slice, and what are length and capacity?
// ======================================================================

// Adding elements: use append and always assign the result back.

//     nums := []int{1, 2}
//     nums = append(nums, 3)          // one element: [1 2 3]
//     nums = append(nums, 4, 5)       // several: [1 2 3 4 5]
//     nums = append(nums, other...)   // a whole slice, note the ...

// append may return a slice backed by a new array. If you write append(nums, 3) without nums =, the result is thrown away, and Go won't compile it.

// Length vs capacity:
// - len(s): how many elements the slice holds right now. You can index s[0] to s[len(s)-1].
// - cap(s): how many elements fit in the underlying array before Go has to allocate a bigger one.

//     s := make([]int, 2, 5)
//     fmt.Println(len(s), cap(s)) // 2 5
//     fmt.Println(s)              // [0 0]
//     // s[3] would panic: it's inside the capacity but beyond len

// What append does with them:
// - If len < cap, it puts the new element in the free space. There's no allocation, and the slice still shares the same array (that's the trap from the subslice question).
// - If len == cap, it allocates a bigger array (roughly double the size for small slices), copies everything into it and returns a slice pointing there.

// You can watch it happen:

//     var s []int
//     for i := 0; i < 5; i++ {
//         s = append(s, i)
//         fmt.Println(len(s), cap(s))
//     }
//     // 1 1, 2 2, 3 4, 4 4, 5 8

// Tip: if you know roughly how many elements you'll add, reserve the room up front so append never has to reallocate:

//     res := make([]int, 0, n) // len 0, room for n

// Make sure the length is 0 here. make([]int, n) already holds n zeros, and append adds after them, so you'd end up with 2n elements.

// ======================================================================
// Q6: How do I add all of one slice onto another?
// ======================================================================

// Use append with ... after the second slice:

//     a := []int{1, 2}
//     b := []int{3, 4, 5}
//     a = append(a, b...)
//     fmt.Println(a) // [1 2 3 4 5]

// append takes single elements, so the ... unpacks b into them. Without it, append(a, b) won't compile: cannot use b (variable of type []int) as int value.

// If you want a new slice and need to keep a and b unchanged:

//     c := slices.Concat(a, b) // Go 1.22+, import "slices"

// This always allocates a fresh array, and it also takes more than two slices: slices.Concat(a, b, d).

// Watch out: if a is a subslice of something else, such as a := nums[0:2], then append(a, b...) can overwrite nums because of the spare-capacity trap from earlier. Use slices.Concat, or cap it first with nums[0:2:2], if the original must stay unchanged.

// The two slices need to have the same element type. To join a []int onto a [][]int as a single new row, write groups = append(groups, b) without the ....

// ======================================================================
// Q7: How do I run a function at the same time as the rest of the program?
// ======================================================================

// Put go in front of the function call. That starts it as a goroutine, which runs alongside the rest of the program:

//     go doWork(x)

// The catch: your program won't wait for it. When main returns, every goroutine is killed, even ones that haven't finished. You have to wait for them on purpose. There are two common ways.

// 1. sync.WaitGroup: wait for several goroutines to finish

//     import "sync"

//     var wg sync.WaitGroup
//     for _, chunk := range groups {
//         wg.Add(1)
//         go func() {
//             defer wg.Done()
//             process(chunk)
//         }()
//     }
//     wg.Wait() // blocks until every Done() has been called

//    On Go 1.25+ you can shorten this to wg.Go(func() { process(chunk) }), which handles Add and Done for you.

// 2. Channels: wait for them and collect their results

//     results := make(chan int)
//     for _, chunk := range groups {
//         go func() {
//             results <- sum(chunk) // send the result
//         }()
//     }
//     total := 0
//     for range groups {
//         total += <-results // receive one result per goroutine
//     }

//    Each <-results waits until some goroutine sends a value, so receiving exactly len(groups) values waits for all of them. Results come back in whatever order the goroutines finish. If the order matters, have each goroutine write to its own index in a results slice and use a WaitGroup instead.

// Things that commonly go wrong:
// - Writing to the same variable from several goroutines (for example total += ... inside each goroutine) is a data race and gives wrong totals. Send the results through a channel, give each goroutine its own slice index, or protect the variable with a sync.Mutex.
// - Loop variables: on Go 1.22+ each iteration gets its own chunk, so the code above is safe. On older versions, pass it in as an argument: go func(c []int) { ... }(chunk).
// - Find races automatically: run go run -race . or go test -race, and Go reports any data race it detects while the program runs.

// For your assignment: if you're splitting nums into k chunks and processing each one in parallel, the channel version (option 2) fits best. You start one goroutine per chunk and add up what comes back.

// ======================================================================
// Q8: How do I wait until several goroutines have finished?
// ======================================================================

// Use sync.WaitGroup. Last answer touched on it briefly; here are the full rules.

//     import "sync"

//     var wg sync.WaitGroup
//     for i := 0; i < k; i++ {
//         wg.Add(1)          // count one more goroutine
//         go func() {
//             defer wg.Done() // count it down when it finishes
//             work(i)
//         }()
//     }
//     wg.Wait() // blocks until the count is back to 0

// Rules that matter:
// - Call Add before go, never inside the goroutine. If it's inside, Wait can run before the goroutine has called Add, see a count of 0 and return too early.
// - Use defer wg.Done() as the goroutine's first line. Then Done still runs if the function returns early or panics. If Done never gets called, Wait hangs forever. If every goroutine is stuck, Go crashes with fatal error: all goroutines are asleep - deadlock!.
// - Never copy a WaitGroup. If you pass it to a function, pass a pointer: func worker(wg *sync.WaitGroup). A copy has its own counter, so Done on the copy never reaches the original. go vet catches this.
// - If you know the count up front, wg.Add(k) once before the loop also works.

// Go 1.25+ shortcut: wg.Go handles Add and Done for you:

//     var wg sync.WaitGroup
//     for i := 0; i < k; i++ {
//         wg.Go(func() { work(i) })
//     }
//     wg.Wait()

// If the goroutines can return errors, use errgroup (go get golang.org/x/sync/errgroup). It's a WaitGroup that also returns the first error. Only reach for it if your assignment needs error handling, since it's an extra dependency:

//     var g errgroup.Group
//     for i := 0; i < k; i++ {
//         g.Go(func() error { return work(i) })
//     }
//     if err := g.Wait(); err != nil { ... }

// A WaitGroup only waits; it doesn't collect results. To get values back, have each goroutine write to its own index, for example results[i] = .... That's safe without a lock because no two goroutines touch the same element.

// ======================================================================
// Q9: What is a data race, and how do I avoid one?
// ======================================================================

// A data race happens when two or more goroutines use the same variable at the same time, at least one of them writes to it, and nothing controls the order.

//     count := 0
//     var wg sync.WaitGroup
//     for i := 0; i < 1000; i++ {
//         wg.Add(1)
//         go func() {
//             defer wg.Done()
//             count++ // RACE
//         }()
//     }
//     wg.Wait()
//     fmt.Println(count) // often less than 1000, different each run

// Why it breaks: count++ is really three steps: read count, add 1, write it back. Two goroutines can both read 5, both write 6, and one increment is lost. Officially, Go gives a racy program no guarantees at all. A race on a slice or map can even crash it: fatal error: concurrent map writes.

// How to avoid one. Pick whichever fits:

// 1. Don't share: give each goroutine its own spot. This is the simplest fix and usually the best one.

//     results := make([]int, k)
//     for i := 0; i < k; i++ {
//         wg.Go(func() { results[i] = sum(groups[i]) }) // each writes only its own index
//     }
//     wg.Wait()

//    Different elements of a slice count as different variables, so this is safe. A map is not like this: writing to different keys from several goroutines is still a race.

// 2. Send results through a channel instead of writing to shared variables. This is the channel pattern from the goroutines answer.

// 3. Lock with sync.Mutex when goroutines really do need to update the same thing:

//     var mu sync.Mutex
//     go func() {
//         mu.Lock()
//         count++
//         mu.Unlock()
//     }()

//    Keep the locked part small. Everything between Lock and Unlock runs one goroutine at a time.

// 4. sync/atomic for a simple counter:

//     var count atomic.Int64
//     count.Add(1)
//     fmt.Println(count.Load())

// Finding races: run go run -race . or go test -race ./.... When a race actually happens during the run, Go prints a report with both lines of code involved. It only catches races that happen in that run, so run code that exercises your goroutines.

// In short: a data race is two goroutines changing the same variable without coordinating, which gives wrong or random results. For your assignment, giving each goroutine its own slice index (option 1) avoids races without any locks.

// ======================================================================
// Q10: How do I turn text into numbers and report errors the Go way?
// ======================================================================

// Text to numbers: use the strconv package.

//     import "strconv"

//     n, err := strconv.Atoi("42")             // string -> int
//     f, err := strconv.ParseFloat("3.14", 64) // string -> float64
//     x, err := strconv.ParseInt("ff", 16, 64) // base 16, result is int64

// Each of these returns two values: the number and an error. If parsing fails, the error is non-nil and the number is 0.

// The Go way: check the error right after the call.

//     n, err := strconv.Atoi(s)
//     if err != nil {
//         return 0, err
//     }
//     // use n here

// Go has no exceptions. Errors are ordinary return values, and you handle them where they happen. Don't ignore one with n, _ := strconv.Atoi(s) unless a 0 on bad input really is fine.

// Writing your own function that can fail: make error the last return value.

//     func parseNumbers(line string) ([]int, error) {
//         var nums []int
//         for _, field := range strings.Fields(line) { // splits on any whitespace
//             n, err := strconv.Atoi(field)
//             if err != nil {
//                 return nil, fmt.Errorf("parsing %q: %w", field, err)
//             }
//             nums = append(nums, n)
//         }
//         return nums, nil
//     }

// - fmt.Errorf with %w adds context and keeps the original error inside it. The message reads like: parsing "abc": strconv.Atoi: parsing "abc": invalid syntax.
// - Return nil for the error when everything worked.
// - Start error messages in lowercase and don't end them with punctuation (Go convention), since they often get joined into longer messages.

// Reporting the error at the top (in main): print to stderr and exit with a non-zero code.

//     nums, err := parseNumbers(input)
//     if err != nil {
//         fmt.Fprintln(os.Stderr, "error:", err)
//         os.Exit(1)
//     }

// log.Fatal(err) does the same thing in one line and adds a timestamp. Keep os.Exit and log.Fatal in main only, because a helper function that exits the whole program is hard to test or reuse.

// Common mistakes:
// - Input read from a file or stdin often ends with "\n", and Atoi("42\n") fails. Use strings.TrimSpace(s) first, or split with strings.Fields, which drops whitespace for you.
// - Atoi doesn't accept "3.0" or "1e3". Use ParseFloat for those.
// - Numbers that don't fit give an out of range error and are not silently cut off.

// In short: call strconv.Atoi, check if err != nil straight after, pass the error up with some added context, and print it and exit only in main.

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
