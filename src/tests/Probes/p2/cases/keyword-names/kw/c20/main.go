// Regression test: an interface that embeds two interfaces which BOTH declare the same method.
// Go merges identical methods of embedded interfaces into one (Go 1.14). C# keeps each embed as
// a base interface with the method declared only there, so a lookup of the method on the derived
// interface finds two members and is ambiguous (CS0121). The calls the converter writes are cast
// to the interface go/types resolved, but four sites are not casts the converter can write: the
// generated adapter that forwards to a value of the derived interface when it is assigned to
// another interface (typescript-go internal/compiler: EmitHost passed as a narrower host), a call
// on a type parameter the derived interface constrains, a method value, and hand-written C#. So
// the derived interface redeclares the merged method once, `new`, which hides both inherited
// members; every implementer fills it with the method that fills them.
package main

import "fmt"

type Path string

type PathAlias = Path

type PrinterHost interface {
	lock(p Path) string
}

type SpecifierHost interface {
	lock(p Path) string
	event() string
}

// EmitHost reaches Ref through two declaring interfaces.
type EmitHost interface {
	PrinterHost
	SpecifierHost
	checked(file string) bool
}

type MayBeEmittedHost interface {
	lock(p Path) string
}

// Control: Ref reaches shared through ONE declaring interface by two paths, so nothing merges.
type left interface{ PrinterHost }
type right interface{ PrinterHost }
type shared interface {
	left
	right
}

type Labeler interface {
	lock(p Path) string
	params() string
}

// Nested: EmitHost already merges Ref, and Labeler declares it again.
type LabeledHost interface {
	EmitHost
	Labeler
}

// The same method as Go sees it, spelled through an alias and another parameter name.
type AliasHost interface {
	lock(q PathAlias) string
	sealed() string
}

type AliasedHost interface {
	PrinterHost
	AliasHost
}

// Control: the interface declares the method itself, so there is nothing left to merge.
type OwnHost interface {
	PrinterHost
	SpecifierHost
	lock(p Path) string
}

// Big is assigned to EmitHost: the adapter targets the merging interface.
type Big interface {
	lock(p Path) string
	event() string
	checked(file string) bool
	fixed() int
}

type host struct{}

func (host) lock(p Path) string       { return "ref:" + string(p) }
func (host) event() string            { return "/src" }
func (host) checked(file string) bool { return file == "x" }
func (host) params() string           { return "L" }
func (host) fixed() int               { return 7 }
func (host) sealed() string           { return "/" }

type phost struct{ n int }

func (h *phost) lock(p Path) string       { h.n++; return fmt.Sprint("pref:", p, h.n) }
func (h *phost) event() string            { return "/ptr" }
func (h *phost) checked(file string) bool { return true }

func emit(h MayBeEmittedHost, p Path) string { return h.lock(p) }

func viaEmit(h EmitHost, p Path) string { return h.lock(p) + "|" + h.event() }

func generic[T EmitHost](h T, p Path) string { return h.lock(p) }

func anon(h interface {
	PrinterHost
	SpecifierHost
}) string {
	return h.lock("anon") + h.event()
}

func main() {
	var h EmitHost = host{}
	fmt.Println(h.lock("a.ts"), emit(h, "b.ts"), h.event())

	var s shared = host{}
	fmt.Println(s.lock("shared"), emit(s, "s2"))

	var lh LabeledHost = host{}
	fmt.Println(lh.lock("nested"), lh.params(), emit(lh, "n2"), viaEmit(lh, "n3"))

	var ah AliasedHost = host{}
	fmt.Println(ah.lock("alias"), ah.sealed(), emit(ah, "a2"))

	var oh OwnHost = host{}
	fmt.Println(oh.lock("own"), emit(oh, "o2"), oh.event())

	var b Big = host{}
	fmt.Println(viaEmit(b, "big"), b.fixed())

	var ph EmitHost = &phost{}
	fmt.Println(ph.lock("p1"), emit(ph, "p2"), ph.checked("q"))

	var a any = host{}
	if eh, ok := a.(EmitHost); ok {
		fmt.Println(eh.lock("assert"), eh.checked("x"))
	}
	if lh2, ok := a.(LabeledHost); ok {
		fmt.Println(lh2.lock("assert2"))
	}

	fmt.Println(generic(h, "g1"), generic[EmitHost](host{}, "g2"))

	f := h.lock
	fmt.Println(f("mv"))

	type local interface {
		PrinterHost
		Labeler
	}
	var l local = host{}
	fmt.Println(l.lock("local"), l.params())

	fmt.Println(anon(host{}), anon(h))
}
