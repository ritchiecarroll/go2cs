package main

import (
	"fmt"
	"gyc/hub"
	"gyc/lib"
)

type plain struct {
	hub.Own
	lib.Sealed
}

func main() {
	v := lib.V{Name: "v"}
	fmt.Println(lib.Ask(&plain{hub.Own{Sealed: v}, v}), hub.Ask(&plain{}))
}
