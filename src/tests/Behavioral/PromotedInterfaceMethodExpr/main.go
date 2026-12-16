// A method EXPRESSION of a method an embedded interface promotes (atlas NOTE4): `S.Name` with `type S struct{ namer }`
// cast the bare group `Name`, which bound an unrelated extension of the same name (CS0123), and `(*S).Name` handed
// that extension the struct (CS1503). The expression now walks the embed path to the interface field, and stops at
// the first unexported embed of another package (lib), where the struct's own promoted member takes the call.
package main

import (
	"fmt"
	"sort"

	"PromotedInterfaceMethodExpr/lib"
)

type namer interface {
	Name() string
	Greet(to string) string
}

type impl struct{ n string }

func (i impl) Name() string           { return i.n }
func (i impl) Greet(to string) string { return i.n + " greets " + to }

// S promotes from a depth-1 interface embed.
type S struct{ namer }

type wrap struct{ namer }

// D promotes through a struct embed; P through a pointer embed.
type D struct{ wrap }
type P struct{ *wrap }

// Stringer embeds an interface of its own name, so the field is renamed in C#.
type Stringer struct{ fmt.Stringer }

type str string

func (s str) String() string { return string(s) }

// ops carries a variadic method and a method with two results.
type ops interface {
	Sum(base int, xs ...int) int
	Split(s string) (string, int)
}

type opsImpl struct{}

func (opsImpl) Sum(base int, xs ...int) int {
	for _, x := range xs {
		base += x
	}
	return base
}

func (opsImpl) Split(s string) (string, int) { return s[:1], len(s) }

type O struct{ ops }

// byLen promotes from a standard library interface.
type byLen struct{ sort.Interface }

// Q reaches lib.Open through a pointer embed; Open's walk stops at its unexported mid.
type Q struct{ *lib.Open }

func local() {
	s := S{impl{"s"}}
	byValue := S.Name
	byPointer := (*S).Name
	greet := S.Greet
	fmt.Println(byValue(s), byPointer(&s), greet(s, "go"), (*S).Greet(&s, "ptr"))

	// The expression reads the interface at the call, so a later assignment is seen.
	s2 := s
	s.namer = impl{"changed"}
	fmt.Println(byValue(s2), byValue(s), byPointer(&s))

	d := D{wrap{impl{"d"}}}
	p := P{&wrap{impl{"p"}}}
	fmt.Println(D.Name(d), (*D).Name(&d), P.Name(p), (*P).Name(&p), P.Greet(p, "embed"))

	fmt.Println(Stringer.String(Stringer{str("renamed")}))
}

func crossPackage() {
	h, dp, o, sh := lib.NewHidden("hidden"), lib.NewDeep("deep"), lib.NewOpen("open"), lib.NewShown("shown")
	fmt.Println(lib.Hidden.Name(h), (*lib.Hidden).Greet(&h, "x"))
	fmt.Println(lib.Deep.Name(dp), (*lib.Deep).Name(&dp))
	fmt.Println(lib.Open.Name(o), (*lib.Open).Greet(&o, "y"))
	fmt.Println(lib.Shown.Name(sh), (*lib.Shown).Name(&sh))
}

func shapes() {
	o := O{opsImpl{}}
	sum := O.Sum
	fmt.Println(sum(o, 1), sum(o, 1, 2, 3), (*O).Sum(&o, 1, []int{4, 5}...))
	head, n := O.Split(o, "hello")
	ph, pn := (*O).Split(&o, "xy")
	fmt.Println(head, n, ph, pn)

	l := byLen{sort.StringSlice{"b", "a", "c"}}
	fmt.Println(byLen.Len(l), byLen.Less(l, 0, 1), (*byLen).Less(&l, 1, 0))
	(*byLen).Swap(&l, 0, 1)
	byLen.Swap(l, 1, 2)
	fmt.Println(l.Interface)

	op := lib.NewOpen("q")
	q := Q{&op}
	fmt.Println(Q.Name(q), (*Q).Greet(&q, "z"))
}

func nilPointerEmbed() {
	defer func() { fmt.Println("recovered:", recover() != nil) }()
	var q Q
	fmt.Println(Q.Name(q))
}

func nilInterface() {
	defer func() { fmt.Println("recovered:", recover() != nil) }()
	var s S
	fmt.Println(S.Name(s))
}

func nilPointer() {
	defer func() { fmt.Println("recovered:", recover() != nil) }()
	var s *S
	fmt.Println((*S).Name(s))
}

func main() {
	local()
	crossPackage()
	shapes()
	nilPointerEmbed()
	nilInterface()
	nilPointer()
}
