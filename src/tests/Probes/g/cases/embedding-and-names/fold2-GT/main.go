package main

import (
	"fmt"

	"GT/lib"
)

type X struct{}

func (X) Decode() string { return "X.Decode" }

type Y struct{}

func (Y) Decode() string { return "Y.Decode" }

type L struct{ X }

type D5 L

// S9's non-generic twin: Y is one level down; D5's Decode two, through a pointer embed.
type T9 struct {
	Y
	*D5
}

// The control: the pointer embed holds the shallowest Decode.
type T0 struct {
	*Y
	L
}

func has(v any) string {
	if d, ok := v.(lib.Decoder); ok {
		return d.Decode()
	}
	return "none"
}

func main() {
	t9 := T9{Y{}, &D5{}}
	fmt.Println("T9", has(t9), has(&t9), t9.Decode())
	var d lib.Decoder = t9
	fmt.Println(d.Decode())
	d = &t9
	fmt.Println(d.Decode())
	t0 := T0{&Y{}, L{}}
	fmt.Println("T0", has(t0), has(&t0), t0.Decode())
}
