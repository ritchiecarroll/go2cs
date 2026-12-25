package main

import "fmt"

type point struct{ x int }

func recvInto(p *point, ch chan *point) *point {
	select {
	case p = <-ch:
	}
	return p
}

func recvOk(p *point, ch chan *point) (*point, bool) {
	var ok bool
	select {
	case p, ok = <-ch:
	}
	return p, ok
}

func main() {
	ch := make(chan *point, 2)
	a, b := &point{1}, &point{2}
	ch <- b
	fmt.Println(recvInto(a, ch).x, a.x)
	ch <- b
	q, ok := recvOk(a, ch)
	fmt.Println(q.x, ok, a.x)
	ch <- b
	fmt.Println(plainRecv(a, ch).x, a.x)
	ch <- b
	q, ok = plainOk(a, ch)
	fmt.Println(q.x, ok, a.x)
	r1, r2 := &ring{v: 1}, &ring{v: 2}
	rc := make(chan *ring, 1)
	rc <- r2
	fmt.Println(r1.advance(rc), r1.v)
	ch <- b
	fmt.Println(inClosure(a, ch).x, a.x)
	fmt.Println(nilRecv(a, make(chan *point)), a.x)
}

func plainRecv(p *point, ch chan *point) *point {
	p = <-ch
	return p
}

func plainOk(p *point, ch chan *point) (*point, bool) {
	var ok bool
	p, ok = <-ch
	return p, ok
}

type ring struct {
	v    int
	next *ring
}

func (r *ring) advance(ch chan *ring) int {
	select {
	case r = <-ch:
	}
	return r.v
}

func inClosure(p *point, ch chan *point) *point {
	f := func() {
		select {
		case p = <-ch:
		}
	}
	f()
	return p
}

func nilRecv(p *point, ch chan *point) bool {
	close(ch)
	select {
	case p = <-ch:
	}
	return p == nil
}
