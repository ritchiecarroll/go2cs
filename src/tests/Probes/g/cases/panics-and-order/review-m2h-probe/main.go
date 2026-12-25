package main

import "fmt"

//go:noinline
func ret(n int) []int {
	var s []int
	for i := range n {
		s = append(s, i)
	}
	return s
}

//go:noinline
func assign(n int) (out []int) {
	var s []int
	for i := range n {
		s = append(s, i)
	}
	out = s
	return
}

//go:noinline
func rng(n int) int {
	var s []int
	for i := range n {
		s = append(s, i)
	}
	t := 0
	for _, v := range s {
		t += v
	}
	return t
}

//go:noinline
func capped(n int) []int {
	var s []int
	for i := range n {
		s = append(s, i)
	}
	_ = cap(s)
	return s
}

//go:noinline
func named(n int) (s []int) {
	for i := range n {
		s = append(s, i)
	}
	return
}

//go:noinline
func capSeq(n int) (s []int, caps [8]int) {
	for i := range n {
		s = append(s, i)
		caps[i] = cap(s)
	}
	return
}

//go:noinline
func assignSeq(n int) []int {
	var s []int
	for i := range n {
		s = append(s, i*10)
	}
	t := s
	return t[:len(t):len(t)]
}

//go:noinline
func ifInit(n int) []int {
	var s []int
	for i := range n {
		s = append(s, i)
	}
	if t := s; len(t) > 0 {
		return t
	}
	return nil
}

//go:noinline
func labeled(n int) int {
	var s []int
	for i := range n {
		s = append(s, i)
	}
	t := 0
L:
	for _, v := range s {
		if v > 100 {
			break L
		}
		t += v
	}
	return t
}

func main() {
	for _, n := range []int{3, 5} {
		fmt.Println("ifInit", n, cap(ifInit(n)), "labeled", labeled(n))
	}
	for _, n := range []int{1, 3, 4, 5} {
		s, caps := capSeq(n)
		fmt.Println("capSeq", n, len(s), cap(s), caps)
		fmt.Println("assignSeq", n, assignSeq(n))
	}
	a, b, c, d, e := ret(3), assign(3), rng(3), capped(3), named(3)
	fmt.Println(len(a), cap(a), len(b), cap(b), c, len(d), cap(d), len(e), cap(e))
	for _, n := range []int{1, 2, 3, 4, 5} {
		x, y := ret(n), capped(n)
		fmt.Println(n, cap(x), cap(y))
	}
}
