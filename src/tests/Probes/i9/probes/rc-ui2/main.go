// Go tells unexported names apart by their packages: lib's seal and main's are two methods, and a type can have both. An
// interface of lib's is met by lib's seal, whatever main's is.
package main

import (
	"fmt"

	"UnexportedNameIdentity/lib"
	"UnexportedNameIdentity/mid"
)

type sealer interface{ seal() string }

// Each of these has lib's seal from an interface it embeds, and one of main's.
type own struct{ lib.Sealed }

func (own) seal() string { return "own" }

type ownPointer struct{ lib.Sealed }

func (*ownPointer) seal() string { return "own pointer" }

type ownOnly struct{ lib.Only }

func (ownOnly) seal() string { return "own only" }

type ownMark struct{ lib.Marker }

func (ownMark) mark() {}

type ownNumber struct{ lib.Numbered }

func (ownNumber) number(int) (int, error) { return -1, nil }

type throughHolder struct{ lib.Holder }

func (throughHolder) seal() string { return "own over a holder" }

type throughPointer struct{ *lib.Holder }

func (throughPointer) seal() string { return "own over a pointer" }

type deep struct{ own }

type generic[T any] struct{ lib.Sealed }

func (generic[T]) seal() string { return "own generic" }

type genericOver[T any] struct{ own }
type genericPointer[T any] struct {
	*own
	item T
}
type genericDeep[T any] struct{ generic[T] }
type genericBeside[K comparable, T any] struct {
	value
	lib.Sealed
	items map[K]T
}
type genericInterfaces[T any] struct {
	mid.Sealer
	lib.Sealed
	item T
}

type renamed own

type renamedOwn own

func (renamedOwn) seal() string { return "own renamed" }

type overMid struct{ mid.Own }

func (overMid) seal() string { return "own over mid" }

// These have a seal that is no string method, or a field of the name.
type otherSignature struct{ lib.Sealed }

func (otherSignature) seal() int { return 5 }

type field struct {
	lib.Sealed
	seal string
}

// These have main's seal, or mid's, from another embed.
type value struct{}

func (value) seal() string { return "value" }

type counter struct{ n int }

func (c *counter) seal() string { c.n++; return "counter" }

type of[T any] struct{ held T }

func (of[T]) seal() string { return "of" }

type beside struct {
	value
	lib.Sealed
}
type besideStruct struct {
	value
	lib.V
}
type besideCounter struct {
	counter
	lib.Sealed
}
type besideBox struct {
	*counter
	lib.Sealed
}
type besideGeneric struct {
	of[int]
	lib.Sealed
}
type interfaces struct {
	mid.Sealer
	lib.Only
}

// These replace the interface's other method, one level down, and all but halfPlain have a seal of main's too.
type inner struct{ lib.Sealed }
type half struct{ inner }

func (half) Dec() string  { return "half dec" }
func (half) seal() string { return "half" }

type quarter struct{ half }
type halfPlain struct{ inner }

func (halfPlain) Dec() string { return "half plain dec" }

// These have lib's alone.
type plain struct{ lib.Sealed }

// Only an assertion meets lib.Sealed: mid.Own has a seal of mid's, and a Dec one level further down.
type asserted struct {
	mid.Own
	lib.Sealed
}

// The same, with a deeper Sealed whose seal the converter forwards on halfPlain.
type shelf struct {
	halfPlain
	mid.Own
}
type overShelf struct {
	shelf
	lib.Sealed
}

type belowValue struct{ value }
type besideWrapped struct {
	belowValue
	lib.Wrapped
}

func warm() {
	for _, o := range []lib.Only{&generic[int]{}, &generic[string]{}, &genericOver[int]{}, &genericOver[own]{}, &genericPointer[int]{}, &genericDeep[string]{}, &genericBeside[string, int]{}, &genericInterfaces[int]{}, &genericBeside[int, bool]{}} {
		_ = o
	}
	for _, o := range []mid.Sealer{&genericInterfaces[int]{}} {
		_ = o
	}
}

func main() {
	warm()
	v := lib.V{Name: "v"}
	o := own{v}

	guard(func() { show("own", o, &o) })
	bound := o.seal
	guard(func() { fmt.Println(o.seal(), (&o).seal(), bound(), own.seal(o), sealer(o).seal(), sealer(&o).seal()) })
	p := ownPointer{v}
	guard(func() { show("ownPointer", p, &p) })
	guard(func() { fmt.Println(p.seal(), sealer(&p).seal()) })
	guard(func() { show("throughHolder", throughHolder{lib.Holder{Sealed: v}}, &throughHolder{lib.Holder{Sealed: v}}) })
	guard(func() { show("throughPointer", throughPointer{&lib.Holder{Sealed: v}}, &throughPointer{&lib.Holder{Sealed: v}}) })
	guard(func() { show("deep", deep{o}, &deep{o}) })
	guard(func() { fmt.Println(deep{o}.seal(), sealer(deep{o}).seal()) })
	guard(func() { show("nested", own{own{o}}, own{&lib.Counter{}}) })
	guard(func() { show("generic", generic[int]{v}, generic[string]{v}, &generic[int]{v}, &generic[string]{v}) })
	guard(func() { show("genericOver", genericOver[int]{o}, &genericOver[int]{o}, &genericOver[own]{o}) })
	guard(func() { show("genericPointer", genericPointer[int]{&o, 2}, &genericPointer[int]{&o, 2}) })
	guard(func() { show("genericDeep", genericDeep[string]{generic[string]{v}}, &genericDeep[string]{generic[string]{v}}) })
	guard(func() { show("genericBeside", genericBeside[string, int]{Sealed: v}, &genericBeside[string, int]{Sealed: v}) })
	guard(func() { show("genericInterfaces", genericInterfaces[int]{mid.Own{Sealed: v}, v, 3}, &genericInterfaces[int]{mid.Own{Sealed: v}, v, 3}) })
	shared := &genericBeside[int, bool]{Sealed: &lib.Counter{}}
	guard(func() { fmt.Println(any(shared).(lib.Sealed) == lib.Sealed(shared), lib.Ask(shared), shared.Sealed.(*lib.Counter).N) })
	guard(func() { show("renamed", renamed(o), pointer(renamed(o))) })
	guard(func() { show("renamedOwn", renamedOwn(o), pointer(renamedOwn(o))) })
	guard(func() { show("overMid", overMid{mid.Own{Sealed: v}}, &overMid{mid.Own{Sealed: v}}) })
	guard(func() { show("otherSignature", otherSignature{v}, &otherSignature{v}) })
	guard(func() { show("field", field{v, ""}, &field{v, ""}) })
	guard(func() { show("plain", plain{v}, &plain{v}) })

	n := ownOnly{v}
	guard(func() { fmt.Println("ownOnly:", lib.SealOnly(n), lib.SealOnly(&n), lib.Ask(n), lib.Ask(&n)) })
	guard(func() { fmt.Println("ownMark:", lib.Mark(ownMark{v}), lib.Mark(&ownMark{v})) })
	guard(func() { fmt.Println("ownNumber:", lib.Number(ownNumber{v}), lib.Number(&ownNumber{v})) })

	b := beside{value{}, v}
	guard(func() { show("beside", b, &b) })
	guard(func() { fmt.Println(b.seal(), sealer(b).seal(), sealer(&b).seal()) })
	s := besideStruct{value{}, v}
	guard(func() { show("besideStruct", s, &s) })
	guard(func() { fmt.Println(s.seal(), sealer(s).seal(), sealer(&s).seal()) })
	c := besideCounter{counter{}, v}
	guard(func() { show("besideCounter", c, &c) })
	guard(func() { fmt.Println(c.seal(), sealer(&c).seal(), c.n) })
	x := besideBox{&counter{}, v}
	guard(func() { show("besideBox", x, &x) })
	guard(func() { fmt.Println(x.seal(), sealer(x).seal(), sealer(&x).seal(), x.n) })
	g := besideGeneric{of[int]{}, v}
	guard(func() { show("besideGeneric", g, &g) })
	guard(func() { fmt.Println(g.seal(), sealer(g).seal(), sealer(&g).seal()) })
	i := interfaces{mid.Own{Sealed: v}, v}
	guard(func() { fmt.Println("interfaces:", mid.Seal(i), mid.Seal(&i), lib.SealOnly(i), lib.SealOnly(&i)) })

	h := half{inner{v}}
	guard(func() { show("half", h, &h) })
	guard(func() { show("quarter", quarter{h}, &quarter{h}) })
	guard(func() { show("halfPlain", halfPlain{inner{v}}, &halfPlain{inner{v}}) })
	guard(func() { fmt.Println(h.seal(), quarter{h}.seal(), sealer(quarter{h}).seal(), lib.Sealed(quarter{h}).Dec()) })

	both := asserted{mid.Own{Sealed: lib.V{Name: "other"}}, v}
	guard(func() { fmt.Println(lib.Ask(both), "|", mid.Ask(both), "|", ask(both), "|", lib.Ask(&both), "|", mid.Ask(&both), "|", ask(&both)) })

	over := overShelf{shelf{halfPlain{inner{lib.V{Name: "deep"}}}, both.Own}, v}
	guard(func() { fmt.Println(lib.Ask(over), "|", mid.Ask(over), "|", ask(over), "|", lib.Ask(&over), "|", mid.Ask(&over), "|", ask(&over)) })

	// Another package's unexported method neither hides nor ties with one of this package's.
	wrapped := besideWrapped{belowValue{value{}}, lib.NewWrapped("wrapped")}
	guard(func() { fmt.Println(wrapped.seal(), "|", lib.Ask(wrapped), "|", mid.Ask(wrapped), "|", ask(wrapped), "|", lib.Ask(&wrapped), "|", ask(&wrapped)) })
	guard(func() { fmt.Println(mid.Direct()) })
	two := mid.NewBoth("two")
	guard(func() { fmt.Println(lib.Ask(two), "|", mid.Ask(two), "|", ask(two), "|", lib.Ask(&two), "|", mid.Ask(&two)) })
	guard(func() { fmt.Println(lib.Ask(mid.BothCounter{}), "|", mid.Ask(mid.BothCounter{}), "|", lib.Ask(&mid.BothCounter{}), "|", mid.Ask(&mid.BothCounter{})) })

	// Mid's types, converted here.
	guard(func() { show("mid.Own", mid.Own{Sealed: v}, &mid.Own{Sealed: v}) })
	guard(func() { show("mid.Deep", mid.Deep{Own: mid.Own{Sealed: v}}, &mid.Deep{Own: mid.Own{Sealed: v}}) })
	guard(func() { show("mid.Plain", mid.Plain{Sealed: v}, &mid.Plain{Sealed: v}) })
	guard(func() { fmt.Println(mid.Seal(mid.Own{Sealed: v}), mid.Seal(overMid{mid.Own{Sealed: v}})) })
}

// show prints what lib and mid see in each value, converted and asserted, and what an assertion here finds.
func guard(f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered:", r)
		}
	}()
	f()
}

func show(name string, values ...lib.Sealed) {
	for _, each := range values {
		guard(func() {
		// An interface of lib's converted to another one of lib's.
		fmt.Println(name+":", lib.Seal(each), "|", lib.SealOnly(each), "|", lib.Ask(each), "|", mid.Ask(each), "|", ask(each))
		})
	}
}

func ask(value any) string {
	if s, ok := value.(sealer); ok {
		return s.seal()
	}
	return "no"
}

func pointer[T any](value T) *T { return &value }
