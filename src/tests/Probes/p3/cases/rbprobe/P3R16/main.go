// Review probe: a func literal that captures a reassigned variable, inside the index of an increment.
package main

import "fmt"

func try(f func() bool) int {
	if f() {
		return 0
	}
	return 1
}

func main() {
	var counts [3]int
	var wants []int
	wants = append(wants, 1, 2, 4)
	for i := range wants {
		counts[try(func() bool { return wants[i] == i+1 })]++
	}
	m := map[int]int{}
	for i := range wants {
		m[try(func() bool { return wants[i] == i+1 })] += 10
	}
	fmt.Println(counts, m)
}
