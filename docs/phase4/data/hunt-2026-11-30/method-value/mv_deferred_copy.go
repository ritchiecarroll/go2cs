package main

import "fmt"

type T struct{ n int }

func (t T) show()         { fmt.Println("show", t.n) }
func (t *T) pshow()       { fmt.Println("pshow", t.n) }
func (t T) val(c int) int { return t.n + c }

func a() {
	t := T{1}
	defer t.show()
	defer t.pshow()
	t.n = 5
}

func b() {
	t := T{1}
	done := make(chan int)
	go func(x int) { done <- x }(t.val(0))
	defer t.show()
	g := func() int { return t.n }
	pt := &t
	pt.n = 2
	fmt.Println(g(), <-done)
}

func main() { a(); b() }
