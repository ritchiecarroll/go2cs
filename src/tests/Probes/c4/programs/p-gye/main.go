package main

import (
	"fmt"
	"gye/hub"
	"gye/lib"
)

type plain struct {
	hub.Own
	lib.Sealed
}

func main() {
	v := lib.V{Name: "v"}
	fmt.Println(lib.Ask(&plain{hub.Own{Sealed: v}, v}))
}
