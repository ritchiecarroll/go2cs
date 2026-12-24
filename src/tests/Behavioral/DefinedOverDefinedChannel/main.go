package main

import (
	"fmt"
	"reflect"

	"go2cs/DefinedOverDefinedChannel/events"
)

// A defined type over another defined channel type is a channel: it is made, sent to, received from, ranged and
// closed like its base.

type queue chan int
type requests queue
type backlog requests

func (r requests) put(v int) { r <- v }

// other has queue's underlying type and no other relation to it.
type other chan int

// Over another package's defined channels.
type names events.Names
type pairs events.Pairs
type done events.Done

// Over an instantiated generic channel.
type pipe[T any] chan T
type ints pipe[int]

// One way.
type source <-chan int
type tap source
type sink chan<- int
type drain sink

type server struct {
	in   requests
	stop done
}

func sum[C ~chan int](c C) (total int) {
	for v := range c {
		total += v
	}
	return total
}

func trySend(r requests, v int) bool {
	select {
	case r <- v:
		return true
	default:
		return false
	}
}

func kind(x any) string {
	switch x.(type) {
	case queue:
		return "queue"
	case requests:
		return "requests"
	case backlog:
		return "backlog"
	case chan int:
		return "chan int"
	}
	return "other"
}

func main() {
	r := make(requests, 2)
	r.put(7)
	fmt.Println(cap(r), len(r), <-r)

	fmt.Println(trySend(r, 1), trySend(r, 2), trySend(r, 3))
	b := backlog(r)
	fmt.Println(<-b, len(r), b == backlog(r))
	q := queue(b)
	fmt.Println(<-q)

	// Between two channel types that only share the underlying type.
	o := other(q)
	o <- 4
	fmt.Println(<-queue(o), kind(q), kind(r), kind(b), kind((chan int)(b)))

	n := make(names, 1)
	n <- "a"
	fmt.Println(<-events.Names(n))

	p := make(pairs, 1)
	p <- [2]int{1, 2}
	fmt.Println(<-p)
	close(p)
	zero, ok := <-p
	fmt.Println(zero, len(zero), ok)

	i := make(ints, 3)
	i <- 1
	i <- 2
	close(i)
	fmt.Println(sum(i), sum(pipe[int](i)))

	c := make(chan int, 1)
	var t tap = c
	var d drain = c
	d <- 8
	fmt.Println(<-t)
	d <- 9
	fmt.Println(<-source(t))
	fmt.Println(reflect.TypeOf(t).ChanDir(), reflect.TypeOf(d).ChanDir(), reflect.TypeOf(done(nil)).ChanDir(), reflect.TypeOf(r).ChanDir())
	fmt.Printf("%T %T %T %T %v\n", r, b, n, t, reflect.TypeOf(r).Kind())

	stop := make(chan struct{})
	s := server{in: r, stop: stop}
	go func() {
		defer close(stop)
		s.in <- 5
	}()
	<-s.stop
	fmt.Println(<-s.in)

	var none requests
	fmt.Println(none == nil, queue(none) == nil, len(none), requests(nil) == none)
}
