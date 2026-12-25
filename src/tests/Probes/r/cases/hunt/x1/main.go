package main

import (
	"fmt"

	"example.com/x1/lib"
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

	total, p := lib.Total(s...)
	fmt.Println("total", total, lib.IsPile[S](p))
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

func main() {
	check("value", tag{1}, tag{0}, tag{3})
	check("pointer", &ptag{1}, &ptag{0}, &ptag{3})
	check[lib.Both]("interface", tag{1}, &ptag{0}, &ptag{3})
	check("library pointer", &lib.Item{4}, &lib.Item{0})

	fmt.Println(name(lib.Hold(tag{1})), name(lib.Rehold(&ptag{1})), name(lib.Boxed[lib.Both](tag{1})))
	fmt.Println(name(lib.Items()), name(lib.Hold(&lib.Item{1})), name(lib.Direct()))
	fmt.Println(lib.Direct().All())

	d := lib.Direct()
	d = lib.Hold(&lib.Item{9})
	fmt.Println(d.All())
	f := lib.Hold[tag]
	d2 := f(tag{5})
	fmt.Println(d2.All(), name(d2))
}
