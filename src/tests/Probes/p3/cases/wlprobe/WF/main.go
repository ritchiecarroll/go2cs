package main

import (
	"fmt"

	"go2cs/P3WF/lib"
)

type pod struct{ name string }

type valBox struct{ lib.Box[int] }

type ptrBox struct{ *lib.Box[string] }

type podBox struct{ lib.Box[*pod] }

type pairEmbed struct{ lib.Pair[string, int] }

type IntBox = lib.Box[int]

type aliasEmbed struct{ IntBox }

type mid struct{ lib.Box[float64] }

type deep struct {
	mid
	extra int
}

type libDeep struct{ lib.Mid[string] }

// The outer struct's own field shadows the promoted one.
type shadowField struct {
	lib.Box[int]
	Tag string
}

type twoEmbeds struct {
	lib.Box[int]
	lib.Pair[string, int]
}

type other struct{ Tag int }

// Tag is at depth one twice: Go promotes neither.
type clash struct {
	lib.Box[int]
	other
}

type nested struct{ lib.Box[lib.Box[int]] }

type sliceBox struct{ lib.Box[[]int] }

type fnBox struct{ lib.Box[func(int) int] }

type listEmbed struct{ lib.List[int] }

type intsEmbed struct{ lib.Ints }

func nilRead() (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "recovered"
		}
	}()
	var pb ptrBox
	return pb.Val
}

func main() {
	vb := valBox{lib.NewBox(3)}
	vb.Val += 4
	vb.Tag = 9
	vb.Vals = append(vb.Vals, 8)
	vb.M["z"] = 5
	n := 11
	vb.P = &n
	vb.F = func(x int) int { return x * 2 }
	p := &vb.Val
	*p += 100
	fmt.Println(vb.Val, vb.Tag, vb.Vals, len(vb.M), *vb.P, vb.F(vb.Val), vb.Note())
	cp := vb
	cp.Val = -1
	fmt.Println(vb.Val, cp.Val, vb.Box.Val)

	sb := lib.NewBox("s")
	pb := ptrBox{&sb}
	pb.Val += "!"
	pb.Tag++
	pb.SetNote("pn")
	fmt.Println(sb.Val, sb.Tag, pb.Val, pb.Note(), len(pb.Vals))
	fmt.Println(nilRead())

	qb := podBox{lib.NewBox(&pod{name: "a"})}
	qb.Val.name = "b"
	fmt.Println(qb.Val.name, qb.Vals[0].name, qb.M["k"].name)

	pe := pairEmbed{lib.Pair[string, int]{Key: "k", Value: 2, Index: map[string][]int{"k": {1, 2}}}}
	pe.Value++
	pe.Index["j"] = []int{7}
	fmt.Println(pe.Key, pe.Value, len(pe.Index), pe.Index["k"])

	ae := aliasEmbed{lib.NewBox(21)}
	ae.Val *= 2
	fmt.Println(ae.Val, ae.Tag)

	d := deep{mid{lib.NewBox(1.5)}, 3}
	d.Val += 1
	fmt.Println(d.Val, d.Tag, d.extra, d.mid.Val)

	ld := libDeep{lib.Mid[string]{Inner: lib.Inner[string]{In: "in"}, MidTag: "mt"}}
	ld.In += "+"
	fmt.Println(ld.In, ld.MidTag)

	sf := shadowField{lib.NewBox(1), "outer"}
	sf.Box.Tag = 77
	fmt.Println(sf.Tag, sf.Box.Tag, sf.Val)

	te := twoEmbeds{lib.NewBox(5), lib.Pair[string, int]{Key: "x", Value: 6}}
	fmt.Println(te.Val, te.Key, te.Value, te.Tag)

	c := clash{lib.NewBox(2), other{Tag: 40}}
	fmt.Println(c.Box.Tag, c.other.Tag, c.Val)

	ne := nested{lib.NewBox(lib.NewBox(6))}
	ne.Val.Val++
	fmt.Println(ne.Val.Val, ne.Val.Tag, ne.Tag)

	sl := sliceBox{lib.NewBox([]int{1, 2})}
	sl.Val = append(sl.Val, 3)
	fmt.Println(sl.Val, len(sl.Vals))

	fb := fnBox{lib.NewBox(func(x int) int { return x + 1 })}
	fmt.Println(fb.Val(1), fb.Tag)

	le := listEmbed{lib.List[int]{1, 2, 3}}
	ie := intsEmbed{lib.Ints{4, 5}}
	fmt.Println(le.Len(), ie.Len(), le.List[0], ie.Ints[1])
}
