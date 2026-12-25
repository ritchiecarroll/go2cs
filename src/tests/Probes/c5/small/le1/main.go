package main

import (
	"fmt"
	"le1/lib"
)

type byValue struct{}

func (byValue) Name() string { return "byValue" }

type W struct {
	lib.V
	byValue
}

type P struct {
	*lib.V
	n int
}

type D W

func main() {
	var v any = W{}
	_, ok := v.(lib.Sealed)
	fmt.Println(ok, lib.IsSealed(W{}), lib.IsSealed(P{V: &lib.V{}}), lib.IsSealed(D{}))
}
