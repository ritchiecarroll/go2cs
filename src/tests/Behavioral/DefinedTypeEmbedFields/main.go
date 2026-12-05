package main

import (
	"fmt"

	"go/dteflib"
)

// A field reached through an EMBEDDED defined type over a struct is promoted exactly as one reached through the
// struct itself: `type Swapped Pair` has Pair's fields, so a struct embedding Swapped has them too.

type Pair struct{ A, B int }

type Swapped Pair

type Again Swapped

type Box[T any] struct{ V T }

type IntBox Box[int]

type GBox[T any] Box[T]

type direct struct {
	Pair
	Name string
}

type holder struct {
	Swapped
	Name string
}

type pholder struct {
	*Swapped
	Name string
}

type again struct {
	Again
}

type ibox struct {
	IntBox
}

type gbox struct {
	GBox[string]
}

type deeper struct {
	holder
}

// Pair and Swapped both give A and B at the same depth, so neither is promoted; Name is.
type both struct {
	Pair
	Swapped
	Name string
}

type foreign struct {
	dteflib.Swapped
	Name string
}

type pforeign struct {
	*dteflib.Swapped
}

func main() {
	d := direct{Pair{1, 2}, "d"}
	d.A = 10
	fmt.Println("direct", d.A, d.B)

	h := holder{Swapped{3, 4}, "h"}
	h.A += 30
	h.B = 40
	fmt.Println("holder", h.A, h.B, h.Name, h.Swapped.A)

	p := pholder{&Swapped{5, 6}, "p"}
	p.A = 50
	fmt.Println("pholder", p.A, p.B, p.Swapped.A)

	a := again{Again{7, 8}}
	a.B = 80
	fmt.Println("again", a.A, a.B)

	ib := ibox{IntBox{9}}
	ib.V *= 10
	gb := gbox{GBox[string]{"nine"}}
	gb.V += "!"
	fmt.Println("boxes", ib.V, gb.V)

	dp := deeper{holder{Swapped{11, 12}, "deep"}}
	dp.B++
	fmt.Println("deeper", dp.A, dp.B, dp.Name)

	b := both{Pair{13, 14}, Swapped{15, 16}, "both"}
	fmt.Println("both", b.Name, b.Pair.A, b.Swapped.A)

	q := &h.A
	*q = 99
	fmt.Println("address", h.A, h.Swapped.A)

	f := foreign{dteflib.Swapped{A: 17, B: 18}, "f"}
	f.A = 170
	f.Swap()
	fmt.Println("foreign", f.A, f.B, f.Name)

	pf := pforeign{&dteflib.Swapped{A: 19, B: 20}}
	pf.B = 200
	r := &pf.A
	*r = 190
	fmt.Println("pforeign", pf.A, pf.B)
}
