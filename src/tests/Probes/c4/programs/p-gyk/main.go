package main

import (
	"fmt"
	"gyk/hub"
	"gyk/lib"
)

type plain struct {
	hub.Own
	lib.Sealed
}

func main() {
	v := lib.V{Name: "v"}
	p := plain{hub.Own{Sealed: v}, v}
	fmt.Println("value", lib.Ask(p), "pointer", lib.Ask(&p), hub.Seal(&p))
}
