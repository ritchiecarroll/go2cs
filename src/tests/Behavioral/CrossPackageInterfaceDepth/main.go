// A struct embeds a struct of another package, which has a method from an interface it embeds, beside an embed that has
// the method one level higher. Go calls the shallower one, whichever embed comes first, by value and by pointer.
package main

import (
	"CrossPackageInterfaceDepth/lib"
	"fmt"
)

type local interface{ Name() string }

type word string

func (w word) Name() string { return string(w) }

type counted struct{ calls int }

func (c *counted) Name() string { c.calls++; return fmt.Sprint("counted ", c.calls) }

// The other embed is an interface: lib's, or this package's.
type below struct {
	lib.One
	lib.Namer
}
type above struct {
	lib.Namer
	lib.One
}
type belowLocal struct {
	lib.One
	local
}
type aboveLocal struct {
	local
	lib.One
}

// The other's depth is further down, or not visible here.
type twoBelow struct {
	lib.Two
	lib.Namer
}
type hiddenBelow struct {
	lib.Hidden
	lib.Namer
}
type pointerBelow struct {
	*lib.One
	local
}

// The other embed is a type with the method.
type besideWord struct {
	lib.One
	word
}
type besideCounted struct {
	lib.Two
	counted
}

// One more level on top.
type outer struct{ below }

func show(name string, values ...lib.Namer) {
	for _, each := range values {
		fmt.Print(name, ": ", each.Name(), ", ", lib.Call(each), ", ", lib.Ask(each), ", ", local(each).Name(), "\n")
	}
}

func main() {
	deep, near := lib.One{Namer: lib.Fixed("deep")}, lib.Fixed("near")
	b := below{deep, near}
	show("below", b, &b)
	a := above{near, deep}
	show("above", a, &a)
	bl := belowLocal{deep, near}
	show("belowLocal", bl, &bl)
	al := aboveLocal{near, deep}
	show("aboveLocal", al, &al)
	t := twoBelow{lib.Two{One: deep}, near}
	show("twoBelow", t, &t)
	h := hiddenBelow{lib.NewHidden("deep"), near}
	show("hiddenBelow", h, &h)
	p := pointerBelow{&deep, near}
	show("pointerBelow", p, &p)
	w := besideWord{deep, "word"}
	show("besideWord", w, &w)
	c := besideCounted{lib.Two{One: deep}, counted{}}
	show("besideCounted", &c)
	o := outer{b}
	show("outer", o, &o)
	fmt.Println(b.Name(), (&b).Name(), a.Name(), t.Name(), h.Name(), w.Name(), c.Name(), o.Name())

	// The field's value is read at the call.
	n := lib.Namer(&b)
	b.Namer, b.One.Namer = lib.Fixed("changed"), lib.Fixed("changed deep")
	fmt.Println(n.Name(), b.One.Name())
}
