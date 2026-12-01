package main

import "fmt"

type two func(a, b int)
type fifteen func(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o int)

func t1(a, b int) { fmt.Println("t1", a+b) }
func t2(a, b int) { fmt.Println("t2", a+b) }

func q1(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o int) { fmt.Println("q1", a+o) }
func q2(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o int) { fmt.Println("q2", a+o) }

// a local of a named func type that a literal writes: two parameters, then fifteen
func named() {
	w := two(t1)
	defer w(1, 2)
	func() { w = t2 }()
}

func namedGo(done chan bool) {
	w := two(func(a, b int) { t1(a, b); done <- true })
	go w(1, 2)
	func() { w = t2 }()
	<-done
}

func wide() {
	w := fifteen(q1)
	defer w(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)
	func() { w = q2 }()
}

func main() {
	named()
	namedGo(make(chan bool))
	wide()
}
