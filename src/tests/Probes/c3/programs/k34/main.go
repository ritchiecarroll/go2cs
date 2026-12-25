package main

import "fmt"

var g = []int{1}

func put(p *[]int) int { *p = []int{2}; return 9 }
func putArr(p *[2]int) int { p[0]++; return 9 }
func putG() int { g = []int{2}; return 9 }

func main() {
	x, a := []int{1}, [2]int{1, 1}
	switch 2 {
	case put(&x), putArr(&a), putG():
		fmt.Println("nine")
	case func() int { return x[0] }():
		fmt.Println("two")
	}
	switch 2 {
	case func() int { return a[0] }() + 1:
		fmt.Println("no")
	case func() int { return g[0] }():
		fmt.Println("two", a)
	}
	b := [2]int{2, 1}
	switch 2 {
	case func() int { return b[0] }():
		b[0] = 5
		fmt.Println("array", b)
	}
	b[0]++
	switch c := b; 6 {
	case func() int { return c[0] }():
		fmt.Println("copy", b == c)
	}
	n := 0
	for w := []int{0}; n < 3; n++ {
		switch {
		case func() bool { return len(w) == 2 }():
			fmt.Println("grown", n)
		default:
			w = append(w, n)
		}
	}
}
