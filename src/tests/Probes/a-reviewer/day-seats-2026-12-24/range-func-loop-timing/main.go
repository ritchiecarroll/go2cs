// The price of range-over-func loops that never panic: one lowered, one kept as a foreach, and many short kept ones.
package main

import (
	"fmt"
	"slices"
	"time"
)

var blockCh = make(chan int, 1)

func main() {
	s := make([]int, 4_000_000)
	for i := range s {
		s[i] = i
	}
	for round := range 4 {
		t0 := time.Now()
		sum := 0
		for v := range slices.Values(s) {
			sum += v
		}
		d1 := time.Since(t0)
		t0 = time.Now()
		kept := 0
		for v := range slices.Values(s[:300_000]) {
			blockCh <- v
			kept += <-blockCh
		}
		d2 := time.Since(t0)
		t0 = time.Now()
		short := 0
		for i := range 3_000 {
			for v := range slices.Values(s[i : i+2]) {
				blockCh <- v
				short += <-blockCh
			}
		}
		d3 := time.Since(t0)
		fmt.Println(round, sum, kept, short, "| lowered ms", d1.Milliseconds(), "| kept ms", d2.Milliseconds(), "| short ms", d3.Milliseconds())
	}
}
