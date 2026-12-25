// Review probe: programs around an embedded sealed interface of another package that worked before the seat.
package main

import (
	"fmt"
	"reflect"

	"go2cs/P3U1/lib"
)

type sealer interface{ seal() string }

type tagger interface{ tag() string }

type over struct{ lib.Sealed }

func (over) Dec() string { return "over dec" }

type overPtr struct{ lib.Sealed }

func (*overPtr) Dec() string { return "overPtr dec" }

type stamped struct{ lib.Sealed }

func (stamped) stamp() string { return "stamp" }

type sealed interface {
	Dec() string
	seal() string
}

type impl struct{ n string }

func (i impl) Dec() string  { return "impl dec" }
func (i impl) seal() string { return "impl " + i.n }

type wrapSame struct{ sealed }

func (wrapSame) seal() string { return "wrapSame" }

type wrapSameDeep struct{ *wrapSame }

type solo struct{}

func (solo) seal() string { return "solo" }

type square struct{ lib.Base }

func (square) tag() string  { return "!" }
func (square) Name() string { return "square" }

type rect struct{ lib.Base }

func (rect) tag() string { return "?" }

type rectPtr struct{ *lib.Base }

func (*rectPtr) tag() string { return "ptr" }

type level1 struct{ lib.Sealed }
type level2 struct{ level1 }
type level3 struct{ *level2 }

type box[T any] struct {
	lib.Sealed
	item T
}

type boxOver[T any] struct {
	lib.Sealed
	item T
}

func (b boxOver[T]) Dec() string { return fmt.Sprint("box ", b.item) }

type pair[T lib.Sealed] struct{ first, second T }

func (p pair[T]) seal() string { return "pair of " + p.first.Dec() }

type alias = over

type viaAlias struct{ alias }

type S = lib.Sealed

type embedAlias struct{ S }

type holds struct{ lib.Holder }

type holdsPtr struct{ *lib.Holder }

func call[T lib.Sealed](t T) string { return lib.Seal(t) + " " + t.Dec() }

func mine[T sealer](t T) string { return t.seal() }

func ask(value any) string {
	result := "no"
	if s, ok := value.(sealer); ok {
		result = s.seal()
	}
	if t, ok := value.(tagger); ok {
		result += "+" + t.tag()
	}
	return result
}

func show(name string, values ...lib.Sealed) {
	for _, each := range values {
		fmt.Println(name+":", lib.Seal(each), "|", lib.SealOnly(each), "|", lib.Ask(each), "|", ask(each), "|", each.Dec())
	}
}

func kind(s lib.Sealed) string {
	switch each := s.(type) {
	case over:
		return "over " + each.Dec()
	case *over:
		return "*over " + each.Dec()
	case sealer:
		return "sealer " + each.seal()
	}
	return "other"
}

func main() {
	v := lib.V{Name: "v"}
	c := &lib.Counter{}
	show("over", over{v}, &over{v}, over{c})
	show("overPtr", &overPtr{v})
	show("stamped", stamped{v}, &stamped{c})
	show("level", level1{v}, level2{level1{v}}, level3{&level2{level1{c}}}, &level3{&level2{level1{v}}})
	show("box", box[int]{v, 1}, &box[string]{c, "s"}, boxOver[int]{v, 2}, &boxOver[[]int]{v, nil})
	show("alias", alias{v}, viaAlias{alias{v}}, &viaAlias{over{c}}, embedAlias{v}, &embedAlias{S: c})
	show("holds", holds{lib.Holder{Sealed: v}}, holdsPtr{&lib.Holder{Sealed: c}}, struct{ lib.Sealed }{v})
	fmt.Println("counter:", c.N)

	w := wrapSame{impl{"i"}}
	d := wrapSameDeep{&w}
	fmt.Println("same:", w.seal(), w.Dec(), sealed(w).seal(), sealer(&w).seal(), d.seal(), sealed(d).seal(), ask(w), ask(d), lib.Ask(w), mine(w), mine(d))
	fmt.Println("solo:", solo{}.seal(), ask(solo{}), ask(&solo{}), lib.Ask(solo{}), mine(solo{}))

	sq, rc, rp := square{lib.Base{W: 2, H: 3}}, rect{lib.Base{W: 4, H: 5}}, rectPtr{&lib.Base{W: 6, H: 7}}
	fmt.Println("shape:", lib.Describe(sq), "|", lib.Describe(rc), "|", lib.Describe(&rc), "|", lib.Describe(rp), "|", lib.Describe(&rp))
	fmt.Println("tag:", sq.tag(), rc.tag(), rp.tag(), ask(sq), ask(rc), ask(rp), ask(&rp), lib.Tag(sq), lib.Tag(rc), lib.Tag(&rc), lib.Tag(rp), lib.Tag(&rp), lib.Tag(sq.Base))

	p := pair[lib.V]{v, v}
	q := pair[*lib.Counter]{c, c}
	fmt.Println("pair:", p.seal(), q.seal(), ask(p), ask(&q), lib.Ask(p), mine(p))
	fmt.Println("call:", call(v), call(c), call(over{v}), call(&over{c}), call(level2{level1{v}}), call[lib.Sealed](stamped{v}), call(boxOver[int]{v, 3}))
	fmt.Println("kind:", kind(over{v}), kind(&over{v}), kind(stamped{v}), kind(v))

	keys := map[lib.Sealed]int{over{v}: 1, v: 2, c: 3}
	fmt.Println("keys:", keys[over{v}], keys[v], keys[c], keys[stamped{v}], lib.Sealed(over{v}) == lib.Sealed(over{v}))
	fmt.Printf("fmt: %v %+v %v\n", over{v}, stamped{v}, level2{level1{v}})
	for _, each := range []any{over{v}, &overPtr{v}, stamped{v}, w, sq, rc, box[int]{v, 1}} {
		t := reflect.TypeOf(each)
		fmt.Print(t.String(), " ", t.NumMethod())
		for i := range t.NumMethod() {
			fmt.Print(" ", t.Method(i).Name)
		}
		fmt.Print(" ", t.Implements(reflect.TypeFor[lib.Sealed]()), t.Implements(reflect.TypeFor[sealer]()), "; ")
	}
	fmt.Println()

	dec, sealIt := over.Dec, lib.Sealed.Dec
	bound := over{v}.Dec
	fmt.Println("values:", dec(over{v}), sealIt(over{v}), bound(), (*overPtr).Dec(&overPtr{v}))
}
