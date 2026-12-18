package main

import "fmt"

// Elem is a type of this package, and a method promoted to the defined type elemDefined shares its name. The defined
// type's method set entry is a member of the package class where Elem is declared, so it takes the suffix form and a
// forwarder in a holder, as the method it promotes does (CS0102 before).
type Elem struct{ v int }

type elemInner struct{ e Elem }

func (i elemInner) Elem() Elem { return i.e }

type elemBase struct {
	elemInner
	tag string
}

type elemDefined elemBase

type elemer interface{ Elem() Elem }

func elemShape() {
	var d elemDefined
	d.e = Elem{7}
	d.tag = "t"
	f := d.Elem
	var x elemer = d
	fmt.Println(d.Elem().v, f().v, x.Elem().v, elemDefined.Elem(d).v, d.tag)
}
