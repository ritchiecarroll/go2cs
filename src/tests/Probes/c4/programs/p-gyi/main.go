package main

import (
	"fmt"
	"gyi/hub"
	"gyi/lib"
)

type plain struct {
	hub.Own
	lib.Sealed
}

func main() {
	v := lib.V{Name: "v"}
	fmt.Println(lib.Ask(&plain{hub.Own{}, v}))
}
