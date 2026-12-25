package main

import (
	"fmt"
	"reflect"
)

// A generic function puts its T into an interface, and reflect reads an element: the direction of a nil channel is in the
// static type only there.

var pkgRecv <-chan int = pkgChan
var pkgChan = make(chan int, 3)

func kindOf[T any](v T) string {
	switch any(v).(type) {
	case int:
		return "int"
	case <-chan int:
		return "recv"
	}
	return "other"
}

func asRecv[T any](v T) int {
	c := any(v).(<-chan int)
	return cap(c)
}

func isNilRecv[T any](v T) bool {
	return any(v) == any((<-chan int)(nil)) && map[any]bool{(<-chan int)(nil): true}[v]
}

func zero[T any]() T {
	var z T
	return z
}

type cell[T any] struct{ v T }

func (c cell[T]) kind() string { return kindOf(c.v) }

func generic() {
	var none <-chan int
	made := make([]<-chan int, 1)
	missing := map[string]<-chan int{}["x"]

	fmt.Println("nil:", kindOf(none), kindOf[<-chan int](nil), kindOf(zero[<-chan int]()), kindOf(made[0]), kindOf(missing), cell[<-chan int]{}.kind())
	fmt.Println("nil assert:", asRecv(none), asRecv(made[0]), isNilRecv(none), isNilRecv(missing), isNilRecv(zero[<-chan int]()))
	fmt.Println("live:", kindOf(pkgRecv), asRecv(pkgRecv), isNilRecv(pkgRecv), any(pkgRecv) == any((<-chan int)(pkgChan)), kindOf(pkgChan))

	elem := reflect.ValueOf(made).Index(0).Interface()
	value := reflect.ValueOf(map[string]<-chan int{"n": nil}).MapIndex(reflect.ValueOf("n")).Interface()
	_, ok := elem.(<-chan int)
	fmt.Println("reflect:", ok, elem == any(none), value == any(none))

	// Outside of both a nil two-way channel is known to be one.
	var two chan int
	st := struct{ C chan int }{}
	keys := map[any]string{two: "two-way", none: "recv"}
	fmt.Println("two-way:", any(two) == any(none), any(st.C) == any(none), len(keys), keys[two], keys[none], keys[st.C])
	fmt.Println("field:", reflect.ValueOf(st).Field(0).Interface() == any(none), reflect.ValueOf(st).Field(0).Interface() == any(two))
}
