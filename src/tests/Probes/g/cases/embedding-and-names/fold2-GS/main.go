package main

import (
	"fmt"

	"GS/lib"
)

type X struct{}

func (X) Decode() string { return "X.Decode" }

type Y struct{}

func (Y) Decode() string { return "Y.Decode" }

type Gn[T any] struct{ X }

type D Gn[int]

// Y is one level down; D's Decode two, through a pointer embed.
type S9 struct {
	Y
	*D
}

func has(v any) string {
	if d, ok := v.(lib.Decoder); ok {
		return d.Decode()
	}
	return "none"
}

func main() {
	s9 := S9{Y{}, &D{}}
	fmt.Println("S9", has(s9), has(&s9), s9.Decode())
	var d lib.Decoder = s9
	fmt.Println(d.Decode())
	d = &s9
	fmt.Println(d.Decode())
}
