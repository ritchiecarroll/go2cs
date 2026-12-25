package main

import (
	"errors"
	"fmt"
)

type node struct{ val int }

type np *node

type myErr struct{ msg string }

func (e *myErr) Error() string { return e.msg }

type stringer interface{ String() string }

type pt struct{ x, y int }

func (p pt) String() string { return fmt.Sprintf("(%d,%d)", p.x, p.y) }

type ints []int

func param(p *node, ch chan np) int {
	select {
	case p = <-ch:
	}
	return p.val
}

func local(ch chan np) int {
	var q *node
	select {
	case q = <-ch:
	}
	return q.val
}

func localOk(ch chan np) (int, bool) {
	var q *node
	var ok bool
	select {
	case q, ok = <-ch:
	}
	return q.val, ok
}

func named(ch chan *node) int {
	var r np
	select {
	case r = <-ch:
	}
	return r.val
}

func toAny(ch chan int) any {
	var x any
	select {
	case x = <-ch:
	}
	return x
}

func toError(ch chan *myErr) error {
	var e error
	select {
	case e = <-ch:
	}
	return e
}

func toNilError(ch chan *myErr) bool {
	var e error = errors.New("seed")
	select {
	case e = <-ch:
	}
	return e == nil
}

func toStringer(ch chan pt) string {
	var s stringer
	select {
	case s = <-ch:
	}
	return s.String()
}

func toSlice(ch chan ints) int {
	var s []int
	select {
	case s = <-ch:
	}
	return len(s)
}

func escaping(ch chan np) int {
	var q *node
	f := func() int { return q.val }
	select {
	case q = <-ch:
	}
	return f()
}

type flag bool

type arr2 [2]int

type holder struct{ err error }

func (h *holder) take(ch chan *myErr) {
	select {
	case h.err = <-ch:
	}
}

func toMap(ch chan *myErr) string {
	m := map[string]error{}
	select {
	case m["k"] = <-ch:
	}
	return m["k"].Error()
}

func toDeref(ch chan *myErr) string {
	var e error
	pe := &e
	select {
	case *pe = <-ch:
	}
	return e.Error()
}

func namedOk(ch chan int) (int, flag) {
	var v int
	var ok flag
	select {
	case v, ok = <-ch:
	}
	return v, ok
}

func toArray(ch chan arr2) int {
	var a [2]int
	select {
	case a = <-ch:
	}
	return a[0] + a[1]
}

func inClosure(ch chan np) int {
	var q *node
	func() {
		select {
		case q = <-ch:
		}
	}()
	return q.val
}

func (n *node) repoint(ch chan np) int {
	select {
	case n = <-ch:
	}
	return n.val
}

func main() {
	ch := make(chan np, 1)
	ch <- &node{2}
	fmt.Println(param(&node{1}, ch))
	ch <- &node{3}
	fmt.Println(local(ch))
	ch <- &node{4}
	fmt.Println(localOk(ch))
	c2 := make(chan *node, 1)
	c2 <- &node{6}
	fmt.Println(named(c2))
	ci := make(chan int, 1)
	ci <- 7
	fmt.Println(toAny(ci))
	ce := make(chan *myErr, 1)
	ce <- &myErr{"boom"}
	fmt.Println(toError(ce))
	ce <- nil
	fmt.Println(toNilError(ce))
	cp := make(chan pt, 1)
	cp <- pt{1, 2}
	fmt.Println(toStringer(cp))
	cs := make(chan ints, 1)
	cs <- ints{1, 2, 3}
	fmt.Println(toSlice(cs))
	ch <- &node{8}
	fmt.Println(escaping(ch))
	h := &holder{}
	ce <- &myErr{"held"}
	h.take(ce)
	fmt.Println(h.err)
	ce <- &myErr{"mapped"}
	fmt.Println(toMap(ce))
	ce <- &myErr{"deref"}
	fmt.Println(toDeref(ce))
	ci <- 9
	fmt.Println(namedOk(ci))
	ca := make(chan arr2, 1)
	ca <- arr2{4, 5}
	fmt.Println(toArray(ca))
	ch <- &node{10}
	fmt.Println(inClosure(ch))
	ch <- &node{11}
	fmt.Println((&node{1}).repoint(ch))
}
