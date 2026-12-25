package main

import (
	"fmt"

	"example.com/third/base"
)

type S struct{ base.B }

type P struct{ *base.B }

type D struct{ base.Deep }

type N struct{ base.N }

type PN struct{ *base.N }

type W struct {
	base.Shown
	n int
}

type H struct{ base.H }

func main() {
	b := base.NewB("inner")
	fmt.Println(S{}.B == base.B{}, P{&b}.B == &b, D{}.Deep == base.Deep{}, N{}.N == base.N{}, PN{}.N == nil, H{}.H == base.H{})
	w := W{base.NewShown("w"), 1}
	var s fmt.Stringer = w
	fmt.Println(s.String(), w.String(), w.n)
	fmt.Println(b.Error(), base.NewN("n").String(), base.NewH("h").Secret())
}
