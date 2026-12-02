package main

import (
	"fmt"
	"sort"
)

// P6's C2: a core-type channel constraint written with a tilde, so a DEFINED channel type satisfies it.
type IntCh chan int

type Chans[E any] interface{ ~chan E }

func Send[C ~chan E, E any](c C, v E) { c <- v }

func Recv[C ~chan E, E any](c C) E { return <-c }

func RecvOk[C ~chan E, E any](c C) (E, bool) {
	v, ok := <-c
	return v, ok
}

func LenCap[C ~chan E, E any](c C) (int, int) { return len(c), cap(c) }

func Close[C Chans[E], E any](c C) { close(c) }

func Drain[C ~chan E, E any](c C) []E {
	var s []E
	for v := range c {
		s = append(s, v)
	}
	return s
}

func Make[C ~chan E, E any](n int) C { return make(C, n) }

func Fan[C ~chan E, E any](out C, ins ...C) {
	for _, in := range ins {
		for v := range in {
			out <- v
		}
	}
	close(out)
}

func main() {
	c := make(IntCh, 4)
	Send(c, 1)
	Send(c, 2)
	l, k := LenCap(c)
	fmt.Println(l, k, Recv(c))
	Close(c)
	fmt.Println(Drain(c))
	v, ok := RecvOk(c)
	fmt.Println(v, ok)

	s := Make[chan string](2)
	Send(s, "a")
	fmt.Printf("%T %d %d\n", s, len(s), cap(s))
	close(s)
	fmt.Println(Drain(s))

	a, b := make(IntCh, 2), make(IntCh, 2)
	a <- 1
	a <- 2
	b <- 3
	close(a)
	close(b)
	out := make(IntCh, 3)
	Fan(out, a, b)
	got := Drain(out)
	sort.Ints(got)
	fmt.Println(got)

	// P3's early read (114134Z, item 3): close deferred and spawned on a channel type parameter.
	p := make(IntCh, 3)
	go Produce(p, 7, 8, 9)
	fmt.Println(Drain(p))
	q := make(chan string)
	CloseLater(q)
	w, ok2 := <-q
	fmt.Printf("%q %v\n", w, ok2)

	// P3's item 4b: a channel type parameter compared with nil.
	var nc IntCh
	var ns chan string
	fmt.Println(IsNil(nc), IsNil(p), NotNil(nc), NotNil(q), IsNil(ns), NilFirst(ns))
}

// Produce sends its values and closes the channel when it returns: the common producer idiom.
func Produce[C ~chan E, E any](c C, vs ...E) {
	defer close(c)
	for _, v := range vs {
		c <- v
	}
}

// CloseLater closes the channel from a new goroutine.
func CloseLater[C ~chan E, E any](c C) { go close(c) }

func IsNil[C ~chan E, E any](c C) bool { return c == nil }

func NotNil[C ~chan E, E any](c C) bool { return c != nil }

// NilFirst writes nil on the left.
func NilFirst[C ~chan E, E any](c C) bool { return nil == c }
