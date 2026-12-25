package main

import (
	"fmt"

	"example.com/probe/lib"
)

type A struct{ lib.C }

func (A) mark() { lib.Log += "own;" }

type b struct{ lib.C }

func (b) mark() { lib.Log += "own;" }

type D struct {
	lib.C
	n int
}

func (D) mark() { lib.Log += "own;" }

type C struct{ lib.C }

func main() {
	v := lib.V{}
	x := b{v}
	fmt.Println(lib.Ask(A{v}), lib.Ask(&A{v}), lib.Ask(b{v}), lib.Ask(&x), lib.Ask(D{v, 1}), lib.Ask(C{v}))
	fmt.Println(lib.Ask(struct{ A }{A{v}}))
}
