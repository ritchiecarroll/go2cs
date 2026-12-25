package main

import "fmt"

type named struct{ A [2]int }

func arrays() any  { return struct{ A [2]int }{[2]int{8, 9}} }
func arraysN() any { return named{[2]int{8, 9}} }

func main() {
	h := arrays()
	r := h.(struct{ A [2]int })
	r.A[0]++
	fmt.Println(h, r)
	h = arraysN()
	n := h.(named)
	n.A[0]++
	fmt.Println(h, n)
	h = struct{ A [2]int }{[2]int{8, 9}}
	r = h.(struct{ A [2]int })
	r.A[0]++
	fmt.Println(h, r)
	r2, ok := h.(struct{ A [2]int })
	r2.A[0]++
	fmt.Println(h, r2, ok)
}
