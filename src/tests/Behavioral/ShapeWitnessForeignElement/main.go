// Shape-witness stage-2 guard: a generic and its constraint in one package,
// instantiated at a FOREIGN pointer element, a foreign value element and an
// own element by two other packages (two assemblies). Both must name the same
// instantiated type: assertions, type switches and == cross in both directions.
package main

import (
	"fmt"

	"ShapeWitnessForeignElement/elem"
	"ShapeWitnessForeignElement/inst1"
	"ShapeWitnessForeignElement/inst2"
	"ShapeWitnessForeignElement/shape"
)

func main() {
	p := &elem.Item{N: "a"}
	a, b := inst1.Box(p), inst2.Box(p)
	fmt.Println(a == b)
	fmt.Println(inst2.Is(a))
	fmt.Println(inst1.Is(b))
	_, ok := a.(shape.Box[*elem.Item])
	fmt.Println(ok)

	t1, t2 := inst1.TagBox("x"), inst2.TagBox("x")
	fmt.Println(t1 == t2)
	fmt.Println(inst2.Is(t1))

	o := &shape.Own{N: "o"}
	fmt.Println(inst1.OwnBox(o) == inst2.OwnBox(o))
	fmt.Println(inst1.Is(inst2.OwnBox(o)))

	v := shape.OwnVal("v")
	fmt.Println(inst1.OwnValBox(v) == shape.OwnValBox(v))
	fmt.Println(inst1.Is(shape.OwnValBox(v)))
	fmt.Println(inst1.NumGot(elem.Num(21)))
	fmt.Println(inst1.SlotName(elem.Item{N: "s"}))
	fmt.Println(inst1.SlotsName([]elem.Item{{N: "a"}, {N: "b"}}))

	fmt.Println(inst1.Describe(p), p.N)
	fmt.Println(inst2.IdentInline(elem.Item{N: "b"}))
	fmt.Println(inst1.Ident(elem.Item{N: "g"}))
	fmt.Println(shape.Wrap(p).Label(), shape.Wrap(elem.Tag("y")).Label())
}
