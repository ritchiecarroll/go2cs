package main

import (
	"fmt"

	"gx5/lib"
)

type Square struct{ side float64 }

func (s Square) Area() float64 { return s.side * s.side }
func (s Square) Name() string   { return "square" }

type Circle struct{ r float64 }

func (c *Circle) Area() float64 { return 3 * c.r * c.r }
func (c *Circle) Name() string   { return "circle" }

type Solid interface {
	lib.Shape
	Volume() float64
}

type Cube struct{ Square }

func (c Cube) Volume() float64 { return c.side * c.side * c.side }

// a type parameter handed on to another package's generic function
func total[T lib.Shape](xs []T) float64 { return lib.Sum(xs) }

// a constraint of two interfaces of another package
func both[T interface {
	lib.Shape
	lib.Named
}](x T) string {
	return lib.Describe(x) + "+" + lib.First(x)
}

func bothNamed[T lib.Both](x T) string { return lib.Describe(x) + "+" + lib.First(x, x) }

func names[T lib.Named](xs []T) []string {
	return lib.Map(xs, func(x T) string { return x.Name() })
}

// sealed shapes in this package
type sealed interface {
	mark() string
	Name() string
}

type base struct{ n string }

func (b base) mark() string { return "base:" + b.n }
func (b base) Name() string { return b.n }

type mid struct {
	base
	extra int
}

type other struct{ id int }

func (o other) ID() int      { return o.id }
func (o other) Name() string { return "other" }

type inner struct{ other }

type top struct { // Name from other (depth 1), mark from mid.base (depth 2)
	mid
	other
}

type topPtr struct {
	*mid
	other
}

type deep struct{ top } // mark at depth 3

type viaIface struct { // Name is ambiguous: no Name, so not sealed
	sealed
	other
}

type viaIface2 struct { // Name from the interface (depth 1) over inner.other (depth 2)
	sealed
	inner
}

type twoBases struct { // mark is ambiguous at depth 2
	mid
	wrap
}

type wrap struct{ base }

// through another package
type Mine struct { // lib.Base at depth 1
	lib.Base
	other
}

type MineDeep struct { // lib.Mid.Base at depth 2, Name from other at depth 1
	lib.Mid
	other
}

type MineDeeper struct{ MineDeep }

type MinePtr struct {
	*lib.Mid
	extra int
}

func try(label string, v any) {
	s, ok := v.(sealed)
	if ok {
		fmt.Println(label, "| sealed:", s.mark(), s.Name())
	} else {
		fmt.Println(label, "| not sealed")
	}
	switch x := v.(type) {
	case lib.Sealed:
		fmt.Println(label, "| lib.Sealed:", lib.Mark(x), x.Name())
	case lib.Named:
		fmt.Println(label, "| lib.Named:", x.Name())
	default:
		fmt.Println(label, "| neither")
	}
	r, ok2 := lib.AsSealed(v)
	fmt.Println(label, "| lib.AsSealed:", r, ok2)
}

func main() {
	sq, ci := Square{2}, &Circle{1}
	fmt.Println("01", lib.Sum([]lib.Shape{sq, ci}), lib.Sum([]Square{{1}, {2}}), lib.Sum([]*Circle{ci}), total([]lib.Shape{sq, ci}), total([]Square{{3}}))
	fmt.Println("02", both(sq), both(sq), bothNamed(sq), bothNamed[lib.Both](sq), bothNamed[lib.Both](ci))
	fmt.Println("03", lib.First[lib.Named](sq, ci), lib.First(sq, sq), lib.First[lib.Named](), lib.First[*Circle](), names([]lib.Named{sq, ci}), names([]Square{sq}))
	fmt.Println("04", lib.Map([]lib.Shape{sq, ci}, func(s lib.Shape) float64 { return s.Area() }), lib.Map([]lib.Both{sq, ci}, lib.Describe[lib.Both]))
	fmt.Println("05", lib.Sum([]Solid{Cube{Square{2}}}), total([]Solid{Cube{Square{1}}, Cube{Square{2}}}), lib.Sum([]Cube{{Square{3}}}))
	b := &lib.Box[lib.Shape]{}
	b.Add(sq)
	b.Add(ci)
	bs := &lib.Box[Solid]{}
	bs.Add(Cube{Square{2}})
	bq := lib.Box[Square]{Items: []Square{{1}, {1}}}
	fmt.Println("06", b.Total(), len(b.Items), bs.Total(), bq.Total())
	var n1, n2 lib.Named = sq, ci
	fmt.Println("07", lib.Pick(n1, n2, false).Name(), lib.Pick[lib.Named](sq, ci, true).Name(), lib.Pick(sq, Square{9}, false).side, lib.Pick[lib.Both](sq, ci, false).Area())

	t := top{mid{base{"t"}, 1}, other{2}}
	try("10 top", t)
	try("11 *top", &t)
	try("12 topPtr", topPtr{&mid{base{"p"}, 1}, other{3}})
	try("13 deep", deep{t})
	try("14 viaIface", viaIface{base{"v"}, other{4}})
	try("15 viaIface2", viaIface2{base{"w"}, inner{other{5}}})
	try("16 twoBases", twoBases{mid{base{"a"}, 1}, wrap{base{"b"}}})
	try("17 mid", mid{base{"m"}, 0})
	try("18 other", other{6})
	try("19 Mine", Mine{lib.Base{N: "mine"}, other{7}})
	try("20 MineDeep", MineDeep{lib.Mid{Base: lib.Base{N: "md"}}, other{8}})
	try("21 *MineDeep", &MineDeep{lib.Mid{Base: lib.Base{N: "pmd"}}, other{9}})
	try("22 MineDeeper", MineDeeper{MineDeep{lib.Mid{Base: lib.Base{N: "mdr"}}, other{10}}})
	try("23 MinePtr", MinePtr{&lib.Mid{Base: lib.Base{N: "mp"}}, 1})
	try("24 lib.Mid", lib.Mid{Base: lib.Base{N: "lm"}})
	try("25 nil", nil)
	try("26 Square", sq)
	fmt.Println("30", t.Name(), t.mark(), t.ID(), t.mid.Name(), deep{t}.Name(), deep{t}.mark(), viaIface2{base{"w"}, inner{other{5}}}.Name(), viaIface2{base{"w"}, inner{other{5}}}.ID())
	md := MineDeep{lib.Mid{Base: lib.Base{N: "md"}}, other{8}}
	fmt.Println("31", md.Name(), md.Mid.Name(), md.N, md.ID(), MineDeeper{md}.Name(), MineDeeper{md}.N)
	f1, f2 := t.Name, md.Mid.Name
	fmt.Println("32", f1(), f2(), top.Name(t), lib.Mid.Name(md.Mid))
}
