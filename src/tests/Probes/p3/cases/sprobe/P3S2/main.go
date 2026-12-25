// Review probe: func literals in the operand of x++ and in a switch's tag, with a captured variable that is reassigned.
package main

import "fmt"

type S struct {
	xs [4]int
	m  map[int]int
}

func try(f func() bool) int {
	if f() {
		return 0
	}
	return 1
}

func at(f func() int) int { return f() }

func cell(f func() *int) *int { return f() }

func main() {
	var wants []int
	wants = append(wants, 1, 2, 4)
	var counts [3]int
	for i := range wants {
		counts[try(func() bool { return wants[i] == i+1 })]++
	}
	fmt.Println("01", counts)

	for i := range wants {
		counts[try(func() bool { return wants[i] == i+1 })]--
	}
	fmt.Println("02", counts)

	m := map[int]int{}
	for i := range wants {
		m[try(func() bool { return wants[i] == i+1 })]++
	}
	fmt.Println("03", m)

	s := S{m: map[int]int{}}
	wants = append(wants, 8)
	for i := range wants {
		s.xs[try(func() bool { return wants[i] == i+1 })]++
		s.m[at(func() int { return wants[i] })]--
	}
	fmt.Println("04", s.xs, s.m)

	grid := [2][2]int{}
	for i := range wants {
		grid[i%2][try(func() bool { return wants[i] > 2 })]++
	}
	fmt.Println("05", grid)

	x := 0
	for i := range wants {
		*cell(func() *int { x += wants[i]; return &x })++
	}
	fmt.Println("06", x)

	k := 0
	for i := 0; i < 3; counts[at(func() int { return wants[k] % 3 })]++ {
		k = i
		i++
	}
	fmt.Println("07", counts)

	if counts[at(func() int { return wants[0] })]++; counts[1] > 0 {
		fmt.Println("08", counts)
	}

	switch counts[at(func() int { return wants[1] })]--; counts[2] {
	default:
		fmt.Println("09", counts)
	}

	f := func() {
		counts[at(func() int { return wants[0] - 1 })]++
	}
	f()
	fmt.Println("10", counts)

	ch := make(chan int, 1)
	ch <- 1
	select {
	case <-ch:
		counts[at(func() int { return wants[1] - 1 })]++
	}
	fmt.Println("11", counts)

loop:
	for i := range wants {
		switch try(func() bool { return wants[i] == i+1 }) {
		case 0:
			continue loop
		case 1:
			fmt.Println("12 first other at", i)
			break loop
		}
	}

	var v any = wants
	v = len(wants)
	switch n := at(func() int { return v.(int) }); n {
	case 4:
		fmt.Println("13 four")
		fallthrough
	default:
		fmt.Println("13 default")
	}

	switch w := func() any { return v }().(type) {
	case int:
		fmt.Println("14 int", w)
	}

	switch y := wants[0]; at(func() int { return y + wants[1] }) {
	case 3:
		fmt.Println("15 three")
	}

	for i := range wants {
		switch {
		case try(func() bool { return wants[i] == i+1 }) == 0:
			counts[0]++
		default:
			counts[1]--
		}
	}
	fmt.Println("16", counts)

	p := &counts
	p[at(func() int { return wants[0] })]++
	(*p)[at(func() int { return wants[0] + 1 })]--
	fmt.Println("17", counts)
}
