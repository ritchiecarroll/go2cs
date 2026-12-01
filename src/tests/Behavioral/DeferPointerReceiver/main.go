package main

import "fmt"

// A deferred or spawned call of a pointer-receiver method on a value variable takes the variable's address at the
// statement, so the method's writes reach the variable itself: a parameter, a named result, a basic-typed local, a
// value receiver, and an array element of each.

type Count int

func (c *Count) Inc() { *c += 10 }

type S struct{ n int }

func (s *S) Bump(k int) { s.n += k }

type Inner struct{ hits int }

func (i *Inner) Add(k int) { i.hits += k }

type SA struct{ arr [2]Inner }

func param(s S) {
	defer func() { fmt.Println("param end", s.n) }()
	defer s.Bump(3)
	fmt.Println("param body", s.n)
}

func result() (s S) {
	s = S{n: 1}
	defer s.Bump(3)
	return
}

func local() {
	var c Count = 1
	defer func() { fmt.Println("local end", int(c)) }()
	defer c.Inc()
}

func structLocal() {
	s := S{n: 1}
	defer func() { fmt.Println("struct local end", s.n) }()
	defer s.Bump(3)
}

func (s S) recv() {
	defer func() { fmt.Println("receiver end", s.n) }()
	defer s.Bump(3)
}

func elemParam(v SA) {
	defer func() { fmt.Println("element param end", v.arr[0].hits) }()
	defer v.arr[0].Add(3)
}

func elemResult() (v SA) {
	defer v.arr[1].Add(5)
	return
}

func (v SA) elemRecv() {
	defer func() { fmt.Println("element receiver end", v.arr[0].hits) }()
	defer v.arr[0].Add(7)
}

func (s *S) bumpDone(k int, done chan bool) { s.n += k; done <- true }

func goParam(s S) {
	done := make(chan bool)
	go s.bumpDone(4, done)
	<-done
	fmt.Println("go param", s.n)
}

func goLocal() {
	var c Count = 1
	done := make(chan bool)
	go c.incDone(done)
	<-done
	fmt.Println("go local", int(c))
}

func (c *Count) incDone(done chan bool) { *c += 10; done <- true }

func main() {
	param(S{n: 1})
	fmt.Println("result", result().n)
	local()
	structLocal()
	S{n: 1}.recv()
	elemParam(SA{})
	fmt.Println("element result", elemResult().arr[1].hits)
	SA{}.elemRecv()
	goParam(S{n: 1})
	goLocal()
	unionRows()
}
