package main

import "fmt"

type IntCh chan int

// a: select with a receive and a send on type-parameter channels
func Sel[C ~chan E, E any](in, out C, v E) string {
	select {
	case x, ok := <-in:
		return fmt.Sprint("recv ", x, ok)
	case out <- v:
		return "sent"
	default:
		return "idle"
	}
}

// b: nil comparison and a nil zero
func IsNil[C ~chan E, E any](c C) bool { return c == nil }

func Zero[C ~chan E, E any]() C {
	var c C
	return c
}

// c: receive as a statement, as an argument, and in an expression
func Skip[C ~chan int](c C) int {
	<-c
	return 10*<-c + twice(<-c)
}

func twice(n int) int { return 2 * n }

// d: range without a variable, and with the blank
func Count[C ~chan E, E any](c C) int {
	n := 0
	for range c {
		n++
	}
	return n
}

// e: conversion to and from the plain channel type
func Plain[C ~chan E, E any](c C) chan E { return (chan E)(c) }

func Wrap[C ~chan E, E any](c chan E) C { return C(c) }

// f: a goroutine sends on the parameter; the function receives
func Ping[C ~chan E, E any](c C, v E) E {
	go func() { c <- v }()
	return <-c
}

// g: receive-only and send-only cores
func Take[C ~<-chan E, E any](c C) E { return <-c }

func Put[C ~chan<- E, E any](c C, v E) { c <- v }

// h: a struct holding the parameter, and a method
type Box[C ~chan E, E any] struct{ c C }

func (b Box[C, E]) Push(v E) { b.c <- v }
func (b Box[C, E]) Pop() E    { return <-b.c }

// i: an element type that is an interface, nil sent
func First[C ~chan E, E any](c C) (E, bool) {
	v, ok := <-c
	return v, ok
}

// j: make without a size, and with a deferred close
func Pipe[C ~chan E, E any](vs ...E) C {
	c := make(C, len(vs))
	defer close(c)
	for _, v := range vs {
		c <- v
	}
	return c
}

func main() {
	in, out := make(IntCh, 1), make(IntCh, 1)
	fmt.Println(Sel(in, out, 5), Sel(in, out, 6))
	in <- 9
	fmt.Println(Sel(in, out, 7))
	var nilc IntCh
	fmt.Println(IsNil(nilc), IsNil(in), Zero[IntCh]() == nil)
	c := make(chan int, 3)
	c <- 1
	c <- 2
	c <- 3
	fmt.Println(Skip(c))
	c <- 4
	c <- 5
	close(c)
	fmt.Println(Count(c))
	p := Plain(in)
	p <- 8
	w := Wrap[IntCh](p)
	fmt.Println(<-w, len(in))
	fmt.Println(Ping(make(chan string), "pong"))
	r := make(chan int, 1)
	Put[chan<- int](r, 3)
	fmt.Println(Take[<-chan int](r))
	b := Box[IntCh, int]{make(IntCh, 1)}
	b.Push(11)
	fmt.Println(b.Pop())
	e := make(chan error, 1)
	e <- nil
	fmt.Println(First(e))
	close(e)
	fmt.Println(First(e))
	fmt.Println(len(Pipe[IntCh](1, 2, 3)))
}
