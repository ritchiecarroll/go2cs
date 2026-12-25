package main

import (
	"fmt"

	"P3PL/lib"
)

// Q's Label is three embeds down, Over2's, behind W, four: Go selects Q's.
type W struct{ lib.Over2 }
type S struct {
	lib.Q
	W
}

func main() {
	s := S{lib.NewQ("q"), W{lib.NewOver2("over2")}}
	s.Label += "+"
	s.Count += 10
	fmt.Println(s.Label, s.Count, s.Q.Label, s.W.Label, s.Q.Count, s.W.Count)
}
