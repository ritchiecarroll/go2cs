package main

import (
	"fmt"

	"g10/lib"
	"g10/hub"
)

type mixed struct {
	hub.Own
	lib.Sealed
}
type mixedOf[T any] struct {
	hub.OwnOf[T]
	lib.Sealed
}
type structs struct {
	hub.Own
	lib.V
}
type structsOf[T any] struct {
	lib.V
	hub.OwnOf[T]
}

func show(name string, v, p any) {
	fmt.Println(name, lib.Ask(v), hub.Ask(v), lib.Ask(p), hub.Ask(p))
}

func main() {
	v := lib.V{N: "v"}
	show("mixed", mixed{Sealed: v}, &mixed{Sealed: v})
	show("mixedOf", mixedOf[int]{Sealed: v}, &mixedOf[int]{Sealed: v})
	show("structs", structs{V: v}, &structs{V: v})
	show("structsOf", structsOf[string]{V: v}, &structsOf[string]{V: v})
}
