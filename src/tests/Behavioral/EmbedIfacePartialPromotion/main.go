// EmbedIfacePartialPromotion guards promotion through an embedded interface that the struct only PARTLY keeps.
// A struct that declares a method shadowing one of the embedded interface's with a DIFFERENT signature implements
// that interface in neither form, yet every other method is still promoted (Go promotes per method). The converter
// gave such a struct no forwarders at all, so an interface it satisfies through a promoted method failed to build:
// modern-go/reflect2's `safeType struct{ reflect.Type; ... }` with `(*safeType) Elem() Type`, whose InterfaceType
// adapter forwarded to a missing NumMethod (CS1929).
package main

import "fmt"

type Shape interface {
	Area() int
	Name() string
	Scale(k int) Shape
}

type square struct{ s int }

func (q square) Area() int         { return q.s * q.s }
func (q square) Name() string      { return "square" }
func (q square) Scale(k int) Shape { return square{q.s * k} }

type Areaer interface{ Area() int }

type Namer interface{ Name() string }

// Sizer names the SHADOWING Scale's signature.
type Sizer interface{ Scale(k int) int }

// NameCode names the SHADOWING Name's signature.
type NameCode interface{ Name() int }

// shadowSig shadows Scale with a different signature on a POINTER receiver: neither form implements Shape.
type shadowSig struct {
	Shape
	k int
}

func (s *shadowSig) Scale(k int) int { return s.Area() * k * s.k }

// shadowVal shadows Name with a different signature on a VALUE receiver: neither form implements Shape.
type shadowVal struct{ Shape }

func (s shadowVal) Name() int { return 7 }

// shadowPtr shadows Name with the SAME signature on a pointer receiver: only *shadowPtr implements Shape.
type shadowPtr struct{ Shape }

func (s *shadowPtr) Name() string { return "ptr-" + s.Shape.Name() }

// plain shadows nothing: both forms implement Shape (the whole-interface record).
type plain struct{ Shape }

// layer holds the interface one struct down and shadows one of its methods.
type layer struct {
	Shape
	depth int
}

func (l *layer) Scale(k int) int { return l.depth * k }

// OrderLayers declares a struct of its own over layer, as gorm's migrator does in ReorderModels. The type belongs to
// this function, whose name is exported, and it is given the promoted methods of the Shape below layer.
func OrderLayers(l *layer) {
	type Dependency struct {
		*layer
		deps []int
	}

	d := Dependency{l, []int{1, 2}}

	var a Areaer = d
	var n Namer = &d

	fmt.Println("local:", d.Area(), d.Name(), d.Scale(2), a.Area(), n.Name(), len(d.deps))
}

func main() {
	g := shadowSig{square{3}, 2}

	var a, ap Areaer = g, &g
	var n, np Namer = g, &g
	var z Sizer = &g

	fmt.Println("sig promoted:", a.Area(), ap.Area(), n.Name(), np.Name(), g.Area(), g.Name())
	fmt.Println("sig shadowed:", g.Scale(5), (&g).Scale(5), z.Scale(5), g.Shape.Scale(5).Area())

	v := shadowVal{square{4}}

	var va, vap Areaer = v, &v
	var vc, vcp NameCode = v, &v

	fmt.Println("val promoted:", va.Area(), vap.Area(), v.Scale(2).Area())
	fmt.Println("val shadowed:", v.Name(), vc.Name(), vcp.Name(), v.Shape.Name())

	p := shadowPtr{square{5}}

	var ps Shape = &p
	var pa Areaer = p

	fmt.Println("ptr:", p.Name(), ps.Name(), ps.Area(), pa.Area(), ps.Scale(2).Name())

	q := plain{square{6}}

	var qs, qsp Shape = q, &q

	fmt.Println("plain:", qs.Name(), qsp.Area(), qs.Scale(3).Area())

	var boxes = []any{g, &g, v, &v, p, &p, q, &q}

	for i, b := range boxes {
		_, isShape := b.(Shape)
		_, isAreaer := b.(Areaer)
		_, isSizer := b.(Sizer)
		_, isNameCode := b.(NameCode)
		fmt.Println("assert", i, isShape, isAreaer, isSizer, isNameCode)
	}

	OrderLayers(&layer{square{7}, 3})
}
