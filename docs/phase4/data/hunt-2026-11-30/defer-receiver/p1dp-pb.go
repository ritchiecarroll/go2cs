package main

import "fmt"

type Count int

func (c *Count) Inc() { *c += 10 }

type S struct{ n int }

func (s *S) Bump(k int) { s.n += k }

type Inner struct{ hits int }

func (i *Inner) Add(k int) { i.hits += k }

var gc Count
var gs S
var garr [2]Inner

// a: package variables
func a() {
	defer func() { fmt.Println("a end", int(gc), gs.n, garr[1].hits) }()
	defer gc.Inc()
	defer gs.Bump(3)
	defer garr[1].Add(5)
	gc, gs.n = 1, 1
}

// b: an array parameter, an array local, a slice element
func b(arr [2]Inner, sl []Inner) {
	var loc [2]Inner
	defer func() { fmt.Println("b end", arr[0].hits, loc[1].hits, sl[0].hits) }()
	defer arr[0].Add(1)
	defer loc[1].Add(2)
	defer sl[0].Add(3)
	sl = []Inner{{100}}
}

// c: a type switch clause variable and an if-init variable
func c(x any) {
	switch v := x.(type) {
	case S:
		defer func() { fmt.Println("c switch end", v.n) }()
		defer v.Bump(3)
	}
	if s := (S{n: 1}); s.n > 0 {
		defer func() { fmt.Println("c if end", s.n) }()
		defer s.Bump(4)
	}
}

// d: a parameter deferred inside a nested closure; two variables from one define
func d(s S) {
	g := func() { defer s.Bump(1) }
	g()
	p, q := S{n: 1}, Count(1)
	defer func() { fmt.Println("d end", s.n, p.n, int(q)) }()
	defer p.Bump(2)
	defer q.Inc()
}

// e: an explicit return of a boxed named result, and a result returned by value while a deferred call writes it
func e() (s S) {
	defer s.Bump(3)
	return S{n: 1}
}

func e2(s S) S {
	defer s.Bump(3)
	return s
}

// f: go on a basic local in a loop, each pass its own variable
func f() {
	done := make(chan bool)
	var keep []*Count
	for i := 0; i < 2; i++ {
		c := Count(i)
		go c.incDone(done)
		<-done
		keep = append(keep, &c)
	}
	fmt.Println("f", int(*keep[0]), int(*keep[1]))
}

func (c *Count) incDone(done chan bool) { *c += 10; done <- true }

func main() {
	a()
	b([2]Inner{}, []Inner{{0}})
	c(S{n: 1})
	d(S{n: 1})
	fmt.Println("e", e().n, e2(S{n: 1}).n)
	f()
}
