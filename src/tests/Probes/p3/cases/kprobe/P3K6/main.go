package main

// A defined channel type that already has the direction, placed in a directional slot.

import (
	"fmt"
	"reflect"
)

type h struct{ R <-chan int }

type C chan int

type RC <-chan int

type SC chan<- int

func t(v any) string { return reflect.TypeOf(v).String() }

func main() {
	ch := make(chan int, 1)
	var rc RC = ch
	var sc SC = ch
	var c C = ch
	var norc RC

	a := []<-chan int{rc, norc}
	b := h{R: rc}
	m := map[string]chan<- int{"a": sc}
	out := make(chan (<-chan int), 1)
	out <- rc
	got := <-out
	fmt.Println("defined directional source:", t(a[0]), t(a[1]), a[1] == nil, t(b.R), t(m["a"]), t(got))

	d := []chan int{c}
	e := []C{c, ch}
	f := []any{rc, sc, c}
	fmt.Println("no direction to add:", t(d[0]), t(e[0]), t(e[1]), t(f[0]), t(f[1]), t(f[2]))

	ch <- 3
	fmt.Println("same channel:", <-a[0], cap(b.R), got == b.R)
}
