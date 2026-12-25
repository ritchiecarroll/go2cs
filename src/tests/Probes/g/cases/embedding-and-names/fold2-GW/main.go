package main

import (
	"fmt"

	"GW/lib"
)

type X struct{}

func (X) Decode() string { return "X.Decode" }

type Gn[T any] struct{ X }

type D Gn[int]
type WDd struct{ D }

// lib.Wrap's Decode is two levels down; X's one, D's entry two, WDd's three.
type WX struct {
	lib.Wrap
	X
}
type WD struct {
	lib.Wrap
	D
}
type WWD struct {
	lib.Wrap
	WDd
}

func has(v any) string {
	if d, ok := v.(lib.Decoder); ok {
		return d.Decode()
	}
	return "none"
}

func main() {
	wx, wwd := WX{}, WWD{}
	fmt.Println("WX", has(wx), has(&wx), wx.Decode())
	fmt.Println("WD", has(WD{}), has(&WD{}))
	fmt.Println("WWD", has(wwd), has(&wwd), wwd.Decode())
}
