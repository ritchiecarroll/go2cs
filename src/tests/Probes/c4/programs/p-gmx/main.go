package main

import (
	"fmt"
	"gmx/hub"
	"gmx/lib"
)

type mixed[T any] struct {
	hub.Own
	lib.Sealed
}
type plain struct {
	hub.Own
	lib.Sealed
}

func main() {
	v := lib.V{Name: "v"}
	m := mixed[int]{hub.Own{Sealed: v}, v}
	p := plain{hub.Own{Sealed: v}, v}
	var c any = lib.Sealed(&m)
	fmt.Println(lib.Ask(m), lib.Ask(p), lib.Ask(&p))
	fmt.Println(lib.Ask(c))
	fmt.Println(lib.Ask(&m))
	fmt.Println(hub.Ask(&m))
}
