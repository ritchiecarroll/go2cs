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

func main() {
	v := lib.V{Name: "v"}
	o := own{v}

	show("own", o, &o)
	bound := o.seal
	fmt.Println(o.seal(), (&o).seal(), bound(), own.seal(o), sealer(o).seal(), sealer(&o).seal())
	p := ownPointer{v}
	show("ownPointer", p, &p)
	fmt.Println(p.seal(), sealer(&p).seal())
	show("throughHolder", throughHolder{lib.Holder{Sealed: v}}, &throughHolder{lib.Holder{Sealed: v}})
	show("throughPointer", throughPointer{&lib.Holder{Sealed: v}}, &throughPointer{&lib.Holder{Sealed: v}})
	show("deep", deep{o}, &deep{o})
	fmt.Println(deep{o}.seal(), sealer(deep{o}).seal())
	show("nested", own{own{o}}, own{&lib.Counter{}})
	show("generic", generic[int]{v}, generic[string]{v}, &generic[int]{v}, &generic[string]{v})
	show("genericOver", genericOver[int]{o}, &genericOver[int]{o}, &genericOver[own]{o})
	show("genericPointer", genericPointer[int]{&o, 2}, &genericPointer[int]{&o, 2})
	show("genericDeep", genericDeep[string]{generic[string]{v}}, &genericDeep[string]{generic[string]{v}})
	show("genericBeside", genericBeside[string, int]{Sealed: v}, &genericBeside[string, int]{Sealed: v})
	show("genericInterfaces", genericInterfaces[int]{mid.Own{Sealed: v}, v, 3}, &genericInterfaces[int]{mid.Own{Sealed: v}, v, 3})
	shared := &genericBeside[int, bool]{Sealed: &lib.Counter{}}
	fmt.Println(any(shared).(lib.Sealed) == lib.Sealed(shared), lib.Ask(shared), shared.Sealed.(*lib.Counter).N)
	show("renamed", renamed(o), pointer(renamed(o)))
	show("renamedOwn", renamedOwn(o), pointer(renamedOwn(o)))
	show("overMid", overMid{mid.Own{Sealed: v}}, &overMid{mid.Own{Sealed: v}})
	show("otherSignature", otherSignature{v}, &otherSignature{v})
	show("field", field{v, ""}, &field{v, ""})
	show("plain", plain{v}, &plain{v})

	n := ownOnly{v}
	fmt.Println("ownOnly:", lib.SealOnly(n), lib.SealOnly(&n), lib.Ask(n), lib.Ask(&n))
	fmt.Println("ownMark:", lib.Mark(ownMark{v}), lib.Mark(&ownMark{v}))
	fmt.Println("ownNumber:", lib.Number(ownNumber{v}), lib.Number(&ownNumber{v}))

	b := beside{value{}, v}
	show("beside", b, &b)
	fmt.Println(b.seal(), sealer(b).seal(), sealer(&b).seal())
	s := besideStruct{value{}, v}
	show("besideStruct", s, &s)
	fmt.Println(s.seal(), sealer(s).seal(), sealer(&s).seal())
	c := besideCounter{counter{}, v}
	show("besideCounter", c, &c)
	fmt.Println(c.seal(), sealer(&c).seal(), c.n)
	x := besideBox{&counter{}, v}
	show("besideBox", x, &x)
	fmt.Println(x.seal(), sealer(x).seal(), sealer(&x).seal(), x.n)
	g := besideGeneric{of[int]{}, v}
	show("besideGeneric", g, &g)
	fmt.Println(g.seal(), sealer(g).seal(), sealer(&g).seal())
	i := interfaces{mid.Own{Sealed: v}, v}
	fmt.Println("interfaces:", mid.Seal(i), mid.Seal(&i), lib.SealOnly(i), lib.SealOnly(&i))

	h := half{inner{v}}
	show("half", h, &h)
	show("quarter", quarter{h}, &quarter{h})
	show("halfPlain", halfPlain{inner{v}}, &halfPlain{inner{v}})
	fmt.Println(h.seal(), quarter{h}.seal(), sealer(quarter{h}).seal(), lib.Sealed(quarter{h}).Dec())

	both := asserted{mid.Own{Sealed: lib.V{Name: "other"}}, v}
	fmt.Println(lib.Ask(both), "|", mid.Ask(both), "|", ask(both), "|", lib.Ask(&both), "|", mid.Ask(&both), "|", ask(&both))

	over := overShelf{shelf{halfPlain{inner{lib.V{Name: "deep"}}}, both.Own}, v}
	fmt.Println(lib.Ask(over), "|", mid.Ask(over), "|", ask(over), "|", lib.Ask(&over), "|", mid.Ask(&over), "|", ask(&over))

	// Another package's unexported method neither hides nor ties with one of this package's.
	wrapped := besideWrapped{belowValue{value{}}, lib.NewWrapped("wrapped")}
	fmt.Println(wrapped.seal(), "|", lib.Ask(wrapped), "|", mid.Ask(wrapped), "|", ask(wrapped), "|", lib.Ask(&wrapped), "|", ask(&wrapped))
	fmt.Println(mid.Direct())
	two := mid.NewBoth("two")
	fmt.Println(lib.Ask(two), "|", mid.Ask(two), "|", ask(two), "|", lib.Ask(&two), "|", mid.Ask(&two))
	fmt.Println(lib.Ask(mid.BothCounter{}), "|", mid.Ask(mid.BothCounter{}), "|", lib.Ask(&mid.BothCounter{}), "|", mid.Ask(&mid.BothCounter{}))

	// Mid's types, converted here.
	show("mid.Own", mid.Own{Sealed: v}, &mid.Own{Sealed: v})
	show("mid.Deep", mid.Deep{Own: mid.Own{Sealed: v}}, &mid.Deep{Own: mid.Own{Sealed: v}})
	show("mid.Plain", mid.Plain{Sealed: v}, &mid.Plain{Sealed: v})
	fmt.Println(mid.Seal(mid.Own{Sealed: v}), mid.Seal(overMid{mid.Own{Sealed: v}}))

	twoMethods()
}

// show prints what lib and mid see in each value, converted and asserted, and what an assertion here finds.
func show(name string, values ...lib.Sealed) {
	for _, each := range values {
		// An interface of lib's converted to another one of lib's.
		fmt.Println(name+":", lib.Seal(each), "|", lib.SealOnly(each), "|", lib.Ask(each), "|", mid.Ask(each), "|", ask(each))
	}
}

func ask(value any) string {
	if s, ok := value.(sealer); ok {
		return s.seal()
	}
	return "no"
}

func pointer[T any](value T) *T { return &value }
