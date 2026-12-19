package main

import "fmt"

// n. The type name of a type instantiated through the pointer-method idiom carries Go's own arguments, *T included,
// whether the C# type drops PT (Tagged) or holds a shape witness in its place (Box, Holder).
func typeNames() {
	var t Tagged[Label, *Label]
	var b Box[Label, *Label]
	var h Holder[Num, *Num]
	fmt.Printf("%T %T %T\n", t, b, h)
	fmt.Printf("%T %T\n", &t, []Box[Num, *Num]{})
	b.Put("x")
	fmt.Printf("%v %v\n", t, b)
	fmt.Printf("%#v %#v\n", t, b)
	var a any = t
	_, ok := a.(Tagged[Label, *Label])
	fmt.Println(ok)
	fmt.Println(bridgedNames[Tally]())
	stampedForms()
	carrierNames()
}

// o. The same types instantiated where PT is the wider SetGetter[T]: Box's Setter[T] takes PT through a bridge witness,
// and the name is still Go's.
func bridgedNames[T any, PT SetGetter[T]]() string {
	var b Box[T, PT]
	var t Tagged[T, PT]
	return fmt.Sprintf("%T %T", b, t)
}

// p. Each declaration form the stamp is written on: a func type (a delegate), a defined slice, array, map and chan, a
// type over an instantiation (plain and witnessed), a parameter whose C# name is escaped, two erased pairs, and a
// pair beside a plain parameter and beside a method constraint.
type FnOf[T any, PT Setter[T]] func(T) T
type SliceOf[T any, PT Setter[T]] []T
type ArrayOf[T any, PT Setter[T]] [2]T
type MapOf[T any, PT Setter[T]] map[string]T
type ChanOf[T any, PT Setter[T]] chan T
type OverTagged[T any, PT Setter[T]] Tagged[T, PT]
type OverBox[T any, PT Setter[T]] Box[T, PT]
type Rec[record any, PR Setter[record]] struct{ v record }
type Uni[union any, PU Setter[union]] struct{ v union }
type Two[A any, PA Setter[A], B any, PB Setter[B]] struct {
	a A
	b B
}
type Beside[U any, T any, PT Setter[T]] struct {
	u U
	v T
}

type Tag string

func (t Tag) String() string { return string(t) }

type Mixed[T any, PT Setter[T], U fmt.Stringer] struct {
	v T
	u U
}

func stampedForms() {
	var fn FnOf[Num, *Num] = func(n Num) Num { return n }
	fmt.Printf("%T\n", fn)
	fmt.Printf("%T %T\n", SliceOf[Num, *Num]{}, ArrayOf[Num, *Num]{})
	fmt.Printf("%T %T\n", MapOf[Num, *Num]{}, make(ChanOf[Num, *Num]))
	fmt.Printf("%T %T\n", OverTagged[Label, *Label]{}, OverBox[Label, *Label]{})
	fmt.Printf("%T %T\n", Rec[Num, *Num]{}, Uni[Label, *Label]{})
	fmt.Printf("%T\n", Two[Num, *Num, Label, *Label]{})
	fmt.Printf("%T %T\n", Beside[string, Num, *Num]{}, Mixed[Num, *Num, Tag]{})
}

// q. A type whose own methods call through a method constraint carries a witness type parameter in C#; its name is
// still Go's, which lists only the type argument.
type Agent interface{ ID() string }

type pod struct{ id string }

func (p *pod) ID() string { return p.id }

type Funcs[T Agent] struct{ v T }

func (f Funcs[T]) Name() string { return f.v.ID() }

func carrierNames() {
	f := Funcs[*pod]{v: &pod{"p1"}}
	fmt.Printf("%T %s\n", f, f.Name())
	fmt.Printf("%T\n", []Funcs[*pod]{})
}
