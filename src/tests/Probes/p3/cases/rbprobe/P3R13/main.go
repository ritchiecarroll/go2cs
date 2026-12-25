// Review probe: the cost of taking the number of an address inside a Go array, one array and two in turn, one goroutine and four.
package main

import (
	"fmt"
	"sync"
	"time"
	"unsafe"
)

//go:noinline
func one(a []int64, rounds int) uintptr {
	total := uintptr(0)
	for i := 0; i < rounds; i++ {
		total += uintptr(unsafe.Pointer(&a[i&63])) & 7
	}
	return total
}

//go:noinline
func two(a, b []int64, rounds int) uintptr {
	total := uintptr(0)
	for i := 0; i < rounds; i++ {
		total += uintptr(unsafe.Pointer(&a[i&63])) & 7
		total += uintptr(unsafe.Pointer(&b[i&63])) & 7
	}
	return total
}

//go:noinline
func bytesOf(a []int64, rounds int) int {
	total := 0
	for i := 0; i < rounds; i++ {
		b := unsafe.Slice((*byte)(unsafe.Pointer(&a[i&31])), 16)
		total += int(b[9])
	}
	return total
}

func timed(name string, f func() uintptr) {
	best := time.Duration(1 << 62)
	var r uintptr
	for k := 0; k < 5; k++ {
		start := time.Now()
		r = f()
		if d := time.Since(start); d < best {
			best = d
		}
	}
	fmt.Printf("%s: result %d, best of 5: %d ms\n", name, r, best.Milliseconds())
}

func main() {
	a, b := make([]int64, 64), make([]int64, 64)
	const rounds = 300000
	timed("one array", func() uintptr { return one(a, rounds) })
	timed("two arrays in turn", func() uintptr { return two(a, b, rounds/2) })
	timed("bytes of an element", func() uintptr { return uintptr(bytesOf(a, rounds)) })
	timed("four goroutines, two arrays each", func() uintptr {
		var wg sync.WaitGroup
		var totals [4]uintptr
		for g := 0; g < 4; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				x, y := make([]int64, 64), make([]int64, 64)
				totals[g] = two(x, y, rounds/2)
			}()
		}
		wg.Wait()
		return totals[0] + totals[1] + totals[2] + totals[3]
	})
}
