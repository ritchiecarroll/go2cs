package main

import (
	"fmt"

	"note1/lib"
)

type pod struct{ name string }

// Outer is exported and embeds an instantiation over an unexported local type.
type Outer struct{ lib.Box[*pod] }

type Named struct {
	Pods lib.Box[*pod]
}

func main() {
	var o Outer
	o.Put(&pod{"a"})
	o.Put(&pod{"b"})
	var n Named
	n.Pods.Put(&pod{"c"})
	fmt.Println(o.Len(), o.First().name, n.Pods.Len(), o.Tag == "")
}
