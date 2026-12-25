package main

import (
	"fmt"
	"reflect"
)

// The pointer to a DEFINED channel type with a direction is one type, whichever way reflect reaches it: the type states
// the direction, so what PointerTo, New, SliceOf and ChanOf bring along with the element says nothing more.
type (
	done      <-chan struct{}
	feed      chan<- []int
	of[T any] <-chan T
	relay     <-chan chan<- int
	behind    *done
	lists     []feed
)

func reached[T any](label string, v T) {
	t, p := reflect.TypeOf(v), reflect.TypeOf((*T)(nil))
	fmt.Println(label, reflect.PointerTo(t) == p, reflect.New(t).Type() == p, reflect.TypeOf(&v) == p, p.Elem() == t,
		reflect.SliceOf(t) == reflect.TypeOf([]T(nil)), reflect.SliceOf(t) == reflect.TypeOf([]T{v}),
		reflect.ChanOf(reflect.RecvDir, t).Elem() == t, reflect.PointerTo(reflect.PointerTo(t)) == reflect.TypeOf((**T)(nil)), p)
}

func pointers() {
	reached("done", done(nil))
	reached("done made", done(make(chan struct{})))
	reached("feed", feed(make(chan []int, 1)))
	reached("of", of[int](nil))
	reached("relay", relay(nil))
	reached("behind", behind(nil))
	reached("lists", lists{nil})

	registry := map[reflect.Type]string{reflect.TypeOf((*done)(nil)): "done", reflect.TypeOf((*feed)(nil)): "feed"}
	fmt.Println(registry[reflect.New(reflect.TypeOf(done(nil))).Type()], registry[reflect.PointerTo(reflect.TypeOf(feed(nil)))])

	// The directions are still there behind the pointer.
	fmt.Println(reflect.PointerTo(reflect.TypeOf(done(nil))).Elem().ChanDir(), reflect.TypeOf((*relay)(nil)).Elem().Elem().ChanDir(),
		reflect.SliceOf(reflect.TypeOf(feed(nil))).Elem().ChanDir(), reflect.TypeOf((*<-chan int)(nil)).Elem())
}
