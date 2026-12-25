package main

import (
	"fmt"

	"g8/lib"
	"g8/lib2"
)

type mixed struct {
	lib2.Own
	lib.Sealed
}
type mixedOf[T any] struct {
	lib2.OwnOf[T]
	lib.Sealed
}
type structs struct {
	lib2.Own
	lib.V
}
type structsOf[T any] struct {
	lib.V
	lib2.OwnOf[T]
}

func show(name string, v, p any) {
	fmt.Println(name, lib.Ask(v), lib2.Ask(v), lib.Ask(p), lib2.Ask(p))
}

func main() {
	v := lib.V{N: "v"}
	show("mixed", mixed{Sealed: v}, &mixed{Sealed: v})
	show("mixedOf", mixedOf[int]{Sealed: v}, &mixedOf[int]{Sealed: v})
	show("structs", structs{V: v}, &structs{V: v})
	show("structsOf", structsOf[string]{V: v}, &structsOf[string]{V: v})
}
