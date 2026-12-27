// ForeignGenericEmbedMethods calls the methods that another package's struct promotes from a generic struct it embeds, `type Outer
// struct{ Gen[string] }`: calls, method values, method expressions and interfaces, on a value, a pointer and a slice element, for
// embeds by value and by pointer, with two type parameters, and through a third package.
package main

import (
	"fmt"

	"ForeignGenericEmbedMethods/lib"
	"ForeignGenericEmbedMethods/mid"
)

type own struct{ lib.Gen[string] }
type mine struct{ lib.Outer }
type third struct{ mid.Mid }
type getter interface{ Get() string }
type tagger interface {
	getter
	Tag() string
}

func outer() {
	o := lib.Outer{Gen: lib.Gen[string]{Name: "a", Val: "v"}}
	fmt.Println(o.Get(), o.Value(), o.Tag(), o.Join("x", "y"))
	fmt.Println(o.With("w", 1))
	get, val, tag, put, with, join := o.Get, o.Value, o.Tag, o.Put, o.With, o.Join
	put("p").Put("q")
	p := &o
	fmt.Println(get(), val(), tag(), p.Get(), p.Value(), p.Self().Val, join("z"))
	fmt.Println(with("w", 2))
	pg, pt := p.Get, p.Tag
	p.Name = "b"
	fmt.Println(pg(), pt())
	o.Each(func(s string) { fmt.Println("each", s) })
	fmt.Println(lib.Outer.Get(o), (*lib.Outer).Tag(p), (*lib.Outer).Value(p))
	defer o.Tag()
	defer fmt.Println(o.Get())
	var g getter = o
	var t tagger = &o
	fmt.Println(g.Get(), t.Tag(), t.Get())
}

func ptr() {
	o := lib.Ptr{Gen: &lib.Gen[int]{Name: "i", Val: 7}}
	f, h := o.Get, o.Put
	h(8)
	fmt.Println(f(), o.Value(), o.Tag(), (&o).Get(), lib.Ptr.Tag(o))
	var t tagger = o
	fmt.Println(t.Tag())
}

func both() {
	b := lib.Both{Gen: lib.Gen[lib.S]{Name: "s"}, Two: lib.Two[string, []int]{M: map[string][]int{}}}
	b.Add("k", []int{1})
	add, at, n := b.Add, b.At, b.Len
	add("l", nil)
	b.Put(lib.S{A: 3})
	fmt.Println(b.Len(), n(), at("k"), b.At("k"), b.Get(), b.Value())
}

func deep() {
	d := lib.Deep{Outer: lib.Outer{Gen: lib.Gen[string]{Name: "d"}}}
	m, t := mine{Outer: d.Outer}, third{Mid: mid.Mid{Outer: d.Outer}}
	a, b, c := d.Tag, m.Tag, t.Tag
	e, f, g := d.Get, m.Get, t.Get
	d.Name, m.Name, t.Name = "D", "M", "T"
	fmt.Println(a(), b(), c(), e(), f(), g())
	fmt.Println(d.Get(), m.Get(), t.Get(), (&d).Value(), (&m).Tag(), (&t).Tag())
	var x tagger = &t
	fmt.Println(x.Get(), x.Tag())
}

func open() {
	o := lib.Open[int]{Gen: lib.Gen[int]{Name: "o", Val: 1}}
	mo := mid.MidOpen{Open: o}
	f, g := o.Value, mo.Tag
	fmt.Println(o.Get(), f(), g(), mo.Get(), mo.Value(), mo.Put(4).Val)
	w := own{Gen: lib.Gen[string]{Name: "w"}}
	v := lib.Over{}
	v.Name = "v"
	h, i := w.Tag, v.Tag
	fmt.Println(h(), w.Get(), i(), v.Get(), v.Value())
	al := lib.Alias{Named: lib.Named{Name: "al", Val: 1.5}}
	j := al.Get
	fmt.Println(j(), al.Value(), al.Tag())
	arr := []lib.Outer{{}, {}}
	arr[1].Put("e")
	k := arr[1].Tag
	arr[1].Name = "arr"
	fmt.Println(k(), arr[1].Get(), arr[1].Value())
}

func main() { outer(); ptr(); both(); deep(); open() }
