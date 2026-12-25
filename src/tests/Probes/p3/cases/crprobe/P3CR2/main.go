package main

import "fmt"

type pt struct{ x, y int }

// Index through the type parameter inside the loop.
func bump[P ~*[2]pt](p P) (s int) {
	for i := range p {
		p[i].x += 10
	}
	for i, e := range p {
		s += e.x + p[i].y
	}
	return
}

func write[P ~*[3]int](p P) (s int) {
	for i, v := range p {
		p[2] = 10
		s += i * v
	}
	return
}

func main() {
	a := [2]pt{{1, 2}, {3, 4}}
	b := [3]int{1, 2, 3}
	fmt.Println(bump(&a), a[0].x, write(&b), b[2])
}
