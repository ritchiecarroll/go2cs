package main

import (
	"fmt"
	"gyj/hub"
	"gyj/lib"
)

type plain struct {
	hub.Own
	lib.Sealed
}

func main() {
	v := lib.V{Name: "v"}
	p := plain{hub.Own{Sealed: v}, v}
	fmt.Println("value", lib.Ask(p), "pointer", lib.Ask(&p), hub.Seal(&p))
	c := plain{hub.Own{Sealed: v}, v}
	var s lib.Sealed = &c
	fmt.Println("as Sealed", lib.Ask(s), lib.Ask(&c))
}
