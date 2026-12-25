package main

import "fmt"

type Arr *[3]int

func rng[P ~*[3]int](p P) (n int) {
	for i := range p {
		n += i + 1
	}
	return
}

func rngv[P ~*[3]int](p P) (n int) {
	for _, v := range p {
		n += v
	}
	return
}

func main() {
	a := &[3]int{1, 2, 3}
	fmt.Println(rng(Arr(a)), rngv(Arr(a)), rng(a), rngv(a))
}
