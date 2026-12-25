package main

import "fmt"

type node struct{ val int }

type np *node

type myErr struct{ msg string }

func (e *myErr) Error() string { return e.msg }

func toAnyT[T any](ch chan T) any {
	var x any
	select {
	case x = <-ch:
	}
	return x
}

func toErrorT[E error](ch chan E) error {
	var e error
	select {
	case e = <-ch:
	}
	return e
}

func fromCore[P ~*node](ch chan P) int {
	var q *node
	select {
	case q = <-ch:
	}
	return q.val
}

func intoCore[C ~chan *node](ch C) int {
	var q np
	select {
	case q = <-ch:
	}
	return q.val
}

func plainCore[P ~*node](p P) int {
	var q *node
	q = p
	return q.val
}

func plainRecv[P ~*node](ch chan P) int {
	var q *node
	q = <-ch
	return q.val
}

func main() {
	ci := make(chan int, 1)
	ci <- 1
	fmt.Println(toAnyT(ci))
	ce := make(chan *myErr, 1)
	ce <- &myErr{"t"}
	fmt.Println(toErrorT(ce))
	cn := make(chan np, 1)
	cn <- &node{3}
	fmt.Println(fromCore(cn))
	cp := make(chan *node, 1)
	cp <- &node{4}
	fmt.Println(intoCore(cp))
}
