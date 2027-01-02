package main

import "fmt"

// Go methods named by C# keywords, promoted through a pointer embed and the value embeds below it. Both keep the address
// they are called on, so the call must reach the box of the embedded value.
type locker interface {
	lock() int
	checked() bool
}

type gate struct {
	holds int
	self  *gate
}

func (g *gate) lock() int     { g.self = g; g.self.holds++; return g.holds }
func (g *gate) checked() bool { g.self = g; return g.self.holds > 1 }

type label struct{ text string }

type inner struct{ gate }

type outer struct {
	label
	inner
}

// overOuter reaches gate two value embeds below the pointer.
type overOuter struct{ *outer }

type withGate struct {
	label
	gate
}

// overWithGate reaches it one value embed below.
type overWithGate struct{ *withGate }

func hold(text string, l locker) { fmt.Println(text, l.checked(), l.lock(), l.lock(), l.checked()) }

func keywordMethods() {
	a := overOuter{&outer{label{"two"}, inner{}}}
	hold("value, two embeds down", a)
	hold("pointer, two embeds down", &a)
	fmt.Println(a.lock(), a.holds, a.self == &a.outer.inner.gate)

	b := overWithGate{&withGate{label{"one"}, gate{}}}
	hold("value, one embed down", b)
	hold("pointer, one embed down", &b)
	fmt.Println(b.lock(), b.holds, b.self == &b.withGate.gate)
}
