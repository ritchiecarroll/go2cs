// Program EmbedAtTwoDepths embeds one type twice, once near and once further down, and reaches its methods through an
// embedded pointer. Go takes the nearest one, so the interface call and the selector must meet the same value.
package main

import "fmt"

type namer interface{ name() string }

type counter interface {
	name() string
	add() int
}

// leaf's methods are the pointer's: add changes the value it is called on and keeps its address, so a copy or the other
// leaf shows.
type leaf struct {
	s    string
	n    int
	self *leaf
}

func (l *leaf) name() string { return l.s }
func (l *leaf) add() int     { l.n++; l.self = l; return l.self.n }

type mid struct{ leaf }

func (m *mid) other() int { return 100 + m.n }

type low struct{ mid }

// near holds the near leaf by pointer, and another one inside mid.
type near struct {
	*leaf
	mid
}

// nearLast is near with the embeds in the other order.
type nearLast struct {
	mid
	*leaf
}

// nearValue holds the near leaf by value.
type nearValue struct {
	mid
	leaf
}

// deeper holds the other leaf two embeds down.
type deeper struct {
	*leaf
	low
}

// tie has two leaves at one depth, so it has neither's methods.
type tie struct {
	mid
	second
}

type second struct{ leaf }

type overNear struct{ *near }
type overNearLast struct{ *nearLast }
type overNearValue struct{ *nearValue }
type overDeeper struct{ *deeper }
type overTie struct{ *tie }
type twoUp struct{ overNear }

func far() mid { return mid{leaf{s: "far", n: 50}} }

func show(what string, c counter) { fmt.Println(what, c.name(), c.add(), c.add()) }

func main() {
	a := &overNear{&near{&leaf{s: "near"}, far()}}
	show("near", a)
	show("near by value", *a)
	fmt.Println(a.name(), a.n, a.leaf.n, a.mid.n, a.other())

	b := &overNearLast{&nearLast{far(), &leaf{s: "near"}}}
	show("nearLast", b)
	fmt.Println(b.name(), b.n, b.mid.n, b.other())

	c := overNearValue{&nearValue{far(), leaf{s: "near"}}}
	show("nearValue", c)
	fmt.Println(c.name(), c.n, c.mid.n, c.other())

	d := overDeeper{&deeper{&leaf{s: "near"}, low{far()}}}
	show("deeper", d)
	fmt.Println(d.name(), d.n, d.mid.n, d.other())

	e := twoUp{*a}
	show("twoUp", e)
	fmt.Println(e.name(), e.n, a.mid.n)

	other, ok := any(a).(interface{ other() int })
	fmt.Println(ok, other.other())

	_, ok = any(overTie{&tie{}}).(namer)
	fmt.Println("tie", ok)

	f := namer.name
	fmt.Println(f(a), f(b), f(c), f(d), f(e))

	keywordMethods()
}
