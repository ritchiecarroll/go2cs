package main

import (
	"fmt"
	"reflect"

	"q1/lib"
)

type W struct{ lib.One }
type WW struct{ W }
type P struct{ lib.POne }

// Tie's two are as deep as One's: Go promotes none.
type Same struct {
	lib.Tie
	W
}

// Tie's two are shallower than One's: they hide it.
type Hidden struct {
	lib.Tie
	WW
}

type HiddenDirect struct {
	lib.Tie
	W W
	lib.Deep
}

type ByPointer struct {
	*lib.Tie
	P
}

// The control: One's is the shallowest.
type Clear struct {
	lib.Deep
	W
}

func show(name string, v any) {
	_, ok := v.(lib.Decoder)
	_, s := v.(fmt.Stringer)
	fmt.Println(name, ok, s, reflect.TypeOf(v).NumMethod())
	fmt.Println("  ", v)
}

func main() {
	show("Same", Same{})
	show("&Same", &Same{})
	show("Hidden", Hidden{})
	show("HiddenDirect", HiddenDirect{})
	show("&ByPointer", ByPointer{Tie: &lib.Tie{}})
	show("Clear", Clear{})
}
