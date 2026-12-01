package main

import "fmt"

var g = [2]int{1, 2}

func f() (r [2]int) {
	r = g
	r[0] = 9
	return
}

func h() (r [2]int) {
	defer func() { r[1] = 7 }()
	return g
}

type S struct{ A [2]int }

var gs = S{[2]int{1, 2}}

func k() (s S) {
	s = gs
	s.A[0] = 5
	return s
}

func main() {
	fmt.Println(f(), g)
	fmt.Println(h(), g)
	fmt.Println(k(), gs)
}
