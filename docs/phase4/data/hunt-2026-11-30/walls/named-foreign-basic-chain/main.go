package main

import (
	"fmt"

	"repro3/dg"
)

type ref dg.Digest

type Local string

type localRef Local

func main() {
	s := "abc"
	r := ref("sha256:" + s)
	r2 := ref(dg.Parse(s))
	r3 := ref(s)
	l := localRef("x" + s)
	l2 := localRef(s)
	fmt.Println(r, r2, r3, l, l2)
	fmt.Println(string(r), string(r2) == "abc", r3 == ref(r2), len(r), dg.Digest(r))
}
