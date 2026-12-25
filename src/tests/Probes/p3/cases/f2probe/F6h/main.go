package main

import (
	"fmt"

	"P3F6h/lib"
)

func main() {
	var c lib.Conv[string, int] = lib.Fixed[string]{}
	var n lib.Namer = lib.ViaStruct[int]{Base: lib.Base{ID: "vs"}}
	var p lib.Namer = lib.ViaPtr[int]{PBase: &lib.PBase{ID: "vp"}}
	var d lib.Namer = &lib.Deep[bool]{Mid: lib.Mid{Base: lib.Base{ID: "dp"}}}
	fmt.Println(c.Do("x"), n.Name(), p.Name(), d.Name())
}
