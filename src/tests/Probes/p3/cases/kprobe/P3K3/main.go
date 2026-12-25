package main

// The direction of a channel value that nothing was stored into (a zero element), and what a type switch or an
// assertion answers for a narrowed channel.

import (
	"fmt"
	"reflect"
)

type h struct{ R <-chan int }

func t(v any) string { return reflect.TypeOf(v).String() }

func zero[T any]() T {
	var z T
	return z
}

func kind(v any) string {
	if _, ok := v.(<-chan int); ok {
		return "recv"
	}
	if _, ok := v.(chan<- int); ok {
		return "send"
	}
	if _, ok := v.(chan int); ok {
		return "both"
	}
	return "other"
}

func single(v any) string {
	switch v.(type) {
	case <-chan int:
		return "recv"
	}
	return "other"
}

func main() {
	ch := make(chan int, 1)

	var a [2]<-chan int
	s := make([]<-chan int, 2)
	m := map[string]<-chan int{}
	k := []<-chan int{1: ch}
	var st h
	var r <-chan int
	p := new(<-chan int)
	closed := make(chan (<-chan int))
	close(closed)
	got, ok := <-closed
	app := append([]chan<- int{}, nil)
	fmt.Println("zero:", t(a[0]), t(s[0]), t(m["x"]), t(k[0]), t(st.R), t(new(h).R), t(r), t(*p))
	fmt.Println("zero more:", t(got), ok, t(app[0]), t(zero[<-chan int]()), t([]h{{}}[0].R), t(h{}.R))
	fmt.Println("zero kinds:", kind(a[0]), kind(s[0]), kind(m["x"]), kind(k[0]), kind(st.R), kind(r), kind(got), kind(app[0]))

	lit := h{R: ch}
	sl := []<-chan int{ch}
	mp := map[string]chan<- int{"a": ch}
	out := make(chan (<-chan int), 1)
	out <- ch
	sent := <-out
	_, isRecv := any(lit.R).(<-chan int)
	_, isBoth := any(lit.R).(chan int)
	_, elemBoth := any(sl[0]).(chan int)
	_, sentBoth := any(sent).(chan int)
	fmt.Println("narrowed kinds:", kind(lit.R), kind(sl[0]), kind(mp["a"]), kind(sent), kind(ch), kind(k[1]))
	fmt.Println("narrowed asserts:", isRecv, isBoth, elemBoth, sentBoth)
	fmt.Println("one case:", single(lit.R), single(ch), single(mp["a"]))
	fmt.Println("in a format:", fmt.Sprintf("%T %T %T", lit.R, mp["a"], ch))
}
