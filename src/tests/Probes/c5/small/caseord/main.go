package main

import "fmt"

var c = make(chan int, 9)

func wait(p *int) int { c <- 1; <-c; *p += 10; return *p }

type t struct{ a, b int }

func two(p **t) (int, int) { c <- 1; <-c; *p = &t{}; return 7, 8 }

func main() {
	a := 1
	switch {
	case a == wait(&a):
		fmt.Println("equal")
	default:
		fmt.Println("not equal")
	}
	p := &t{}
	q := p
	p.a, p.b = two(&p)
	fmt.Println(*q, *p)
	b := 0
	func() { defer func() { fmt.Println(recover(), b) }(); y := 0; fmt.Println(1/y, wait(&b)) }()
}
