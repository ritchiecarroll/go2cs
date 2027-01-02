package main

import (
	"fmt"

	"WitnessTypeOwnConstraint/lib"
)

type tag struct{ n int }

func (t tag) Label() string { return fmt.Sprint("tag", t.n) }
func (t tag) Size() int     { return t.n }

type ptag struct{ n int }

func (t *ptag) Label() string { return fmt.Sprint("ptag", t.n) }
func (t *ptag) Size() int     { return t.n }

func check[S lib.Both](name string, s ...S) {
	fmt.Println("==", name)
	b := lib.Boxed(s...)
	h, ok := b.(*lib.Holder[S])
	fmt.Println("boxed", ok, ok && h.All() != "")

	w := lib.NewWide(s...)
	n := w.Narrow()
	fmt.Println("method", w.Sum(), n.All())

	shelf := lib.NewShelf(s...)
	fmt.Println("field", shelf.H.All(), shelf.Get("first").All())
	shelf.H = *n

	var a any = shelf.Get("first")
	_, ok = a.(*lib.Holder[S])
	fmt.Println("from a map", ok)

	p, q := lib.Pile(s...), lib.Stack(s...)
	fmt.Println("unexported types", p.Total(), len(p.S), q.Total(), lib.NewYard(s...).Total())
	text, heap := lib.Heap(s...)
	fmt.Println("in a body", text, lib.IsHeap[S](heap))
}

func name(x any) string {
	switch x.(type) {
	case *lib.Holder[tag]:
		return "holder of tag"
	case *lib.Holder[*ptag]:
		return "holder of *ptag"
	case *lib.Holder[lib.Both]:
		return "holder of Both"
	case *lib.Holder[*lib.Item]:
		return "holder of *Item"
	}
	return fmt.Sprintf("unknown %T", x)
}

// own is this package's alias of lib's type.
type own[S lib.Labeler] = lib.Holder[S]

func viaOwn[S lib.Labeler](x S) any { return &own[S]{} }

func main() {
	promotedLists()
	promotedLower()

	// Nothing names the type before the assertion: a second C# type for it was a silent false.
	var a any = lib.Hold(tag{1}, tag{0}, tag{3})
	h, same := a.(*lib.Holder[tag])
	fmt.Println(same, h != nil, name(a))

	check("value", tag{1}, tag{0}, tag{3})
	check("pointer", &ptag{1}, &ptag{0}, &ptag{3})
	check[lib.Both]("interface", tag{1}, &ptag{0}, &ptag{3})
	check("library pointer", &lib.Item{4}, &lib.Item{0})

	fmt.Println(name(lib.Hold(tag{1})), name(lib.Rehold(&ptag{1})), name(lib.Boxed[lib.Both](tag{1})))
	fmt.Println(name(lib.Items()), name(lib.Hold(&lib.Item{1})), name(lib.Direct()))

	var d *lib.Holder[*lib.Item] = lib.Direct()
	fmt.Println(d.All())
	d = lib.Hold(&lib.Item{9})
	fmt.Println(d.All())
	f := lib.Hold[tag]
	fmt.Println(name(f(tag{5})))

	fmt.Println(name(lib.ViaAlias(tag{6})))
	index, ok := lib.ViaIndex(tag{7}).(map[string]*lib.Holder[tag])
	fmt.Println(ok, len(index))
	_, ok = viaOwn(tag{8}).(*lib.Holder[tag])
	fmt.Println(ok, lib.IsAlias[tag](a), lib.IsAlias[tag](8), lib.Kind[tag](viaOwn(tag{9})), lib.Kind[tag](nil))

	inPlace()
	forwards()
	twice()
	twiceForms()
}
