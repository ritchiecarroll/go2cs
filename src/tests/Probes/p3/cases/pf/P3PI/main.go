package main

import (
	"fmt"

	"P3PI/lib"
)

// Each struct: the first embed holds Label one level above the second's, so Go selects the first's.

// 1. Args' Label two down; Over2's, behind W, three down.
type W struct{ lib.Over2 }
type S1 struct {
	lib.Args
	W
}

// 2. The same with OverArgs behind W3.
type W3 struct{ lib.OverArgs }
type S5 struct {
	lib.Args
	W3
}

// 3. Args by its other name.
type S6 struct {
	lib.AArgs
	W
}

// 4. PArgs' Label three down, through a pointer and a defined type; Over2's four down.
type W4 struct{ W }
type S7 struct {
	lib.PArgs
	W4
}

// 5. OG, defined over a generic instantiation, behind W5: three down.
type W5 struct{ lib.OG }
type S8 struct {
	lib.Args
	W5
}

// 6. Over2 alone, and beside a deeper Label of the program's own.
type in1 struct{ Label string }
type in2 struct{ in1 }
type in3 struct{ in2 }
type S9 struct {
	lib.Over2
	in3
}

func main() {
	s1 := S1{lib.NewArgs("args"), W{lib.NewOver2("over2")}}
	s1.Label += "+"
	p1 := &s1.Label
	*p1 += "!"
	s1.Count += 10
	fmt.Println("1", s1.Label, s1.Count, s1.Args.Label, s1.W.Label, s1.Args.Count, s1.W.Count)

	s5 := S5{lib.NewArgs("args"), W3{lib.NewOver("over")}}
	s5.Label += "+"
	fmt.Println("2", s5.Label, s5.Count, s5.Args.Label, s5.W3.Label)

	s6 := S6{lib.NewArgs("alias"), W{lib.NewOver2("over2")}}
	s6.Label += "+"
	fmt.Println("3", s6.Label, s6.Count, s6.AArgs.Label, s6.W.Label)

	s7 := S7{lib.NewPArgs("pargs"), W4{W{lib.NewOver2("over2")}}}
	s7.Label += "+"
	q := &s7
	q.Count += 10
	fmt.Println("4", s7.Label, s7.Count, s7.PArgs.Label, s7.W4.Label, s7.PArgs.Count, s7.W4.Count)

	s8 := S8{lib.NewArgs("args"), W5{lib.NewOG("og")}}
	s8.Label += "+"
	fmt.Println("5", s8.Label, s8.Count, s8.Args.Label, s8.W5.Label, s8.W5.V)

	s9 := S9{lib.NewOver2("over2"), in3{in2{in1{"own"}}}}
	s9.Label += "+"
	fmt.Println("6", s9.Label, s9.Count, s9.Over2.Label, s9.in3.Label)
}
