package main

import (
	"fmt"

	"xp5/lib"
)

type own struct {
	lib.Base
	name string
}

type held struct{ *lib.Base }

type deep struct{ own }

type deeper struct{ *deep }

type tagged struct {
	lib.Tag
	n int
}

type both struct {
	lib.Base
	lib.Tag
}

func main() {
	o := &own{name: "o"}
	fmt.Println("Mark own", lib.Mark(o), lib.Mark(o), o.Sum)
	h := &held{&lib.Base{Sum: 10}}
	fmt.Println("Mark held", lib.Mark(h), lib.Mark(*h), h.Sum)
	d := &deep{}
	dd := deeper{d}
	fmt.Println("Mark deep", lib.Mark(d), lib.Mark(dd), lib.Mark(&dd), d.Sum)
	fmt.Println("Mark base", lib.Mark(&lib.Base{Sum: 1}))
	fmt.Println("MarkAll", lib.MarkAll(o, o), lib.MarkAll[*lib.Base](), lib.MarkAll(h, &held{&lib.Base{}}), o.Sum, h.Sum)
	f := lib.Later(o)
	g := lib.Later(*h)
	fmt.Println("Later", f("ab"), f("c"), o.Sum, g("defg"), h.Sum)
	fmt.Println("AsMarked", lib.ViaIface(lib.AsMarked(o)), lib.ViaIface(o), lib.ViaIface(h), lib.ViaIface(dd), o.Sum, h.Sum, d.Sum)
	fmt.Println(lib.Use(o, 5))
	fmt.Println(lib.Use(*h, 6))
	fmt.Println(lib.Use[int](dd, 7))
	fmt.Println("Use", o.Sum, h.Sum, d.Sum)
	t := tagged{lib.Tag{S: "tg"}, 1}
	fmt.Println("Label", lib.Label(t, "p-"), "|", lib.Label(&t, "q-"), "|", lib.Label(lib.Tag{S: "x"}, "r-"))
	fmt.Println("Labels", lib.Labels([]tagged{t, {lib.Tag{S: "u"}, 2}}), lib.Labels([]*tagged{&t}), lib.Labels[lib.Tag](nil))
	fmt.Println("ZeroLabel", lib.ZeroLabel[tagged](), lib.ZeroLabel[lib.Tag]())
	b := &both{lib.Base{Sum: 3}, lib.Tag{S: "bt"}}
	fmt.Println("Both", lib.Both(b, b), "|", lib.Both(o, t), "|", lib.Both(h, &t), "|", b.Sum, o.Sum, h.Sum)
}
