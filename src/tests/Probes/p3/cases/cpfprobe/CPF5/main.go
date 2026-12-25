package main

import "fmt"

type Arr *[3]int

func rng[P ~*[3]int](p P) (n int) {
	for i := range p {
		n += i
	}
	return
}

func rngv[P ~*[3]int](p P) (n int) {
	for _, v := range p {
		n += v
	}
	return
}

func idx[P ~*[3]int](p P) int  { return p[1] }
func set[P ~*[3]int](p P)      { p[1] = 9 }
func sl[P ~*[3]int](p P) []int { return p[:] }

func main() {
	a := &[3]int{1, 2, 3}
	p := Arr(a)
	set(p)
	sl(p)[2] = 7
	fmt.Println(rng(p), rngv(p), idx(p), a[1], a[2])
}
