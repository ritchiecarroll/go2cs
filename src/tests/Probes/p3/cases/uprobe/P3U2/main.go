// Review probe: a struct's own seal beside another package's, by value, by pointer, generic and two levels down.
package main

import (
	"fmt"

	"go2cs/P3U2/hub"
	"go2cs/P3U2/lib"
)

type sealer interface{ seal() string }

type tagger interface{ tag() string }

type own struct{ lib.Sealed }

func (own) seal() string { return "own" }

type ownPtr struct{ lib.Sealed }

func (*ownPtr) seal() string { return "ownPtr" }

type overV struct{ lib.V }

func (overV) seal() string { return "overV" }

type overCounter struct{ *lib.Counter }

func (overCounter) seal() string { return "overCounter" }

type overCounterPtr struct{ *lib.Counter }

func (*overCounterPtr) seal() string { return "overCounterPtr" }

type two struct{ *own }

type three struct{ two }

type threeOwn struct{ *two }

func (threeOwn) seal() string { return "threeOwn" }

type gen[T any] struct {
	lib.Sealed
	item T
}

func (g gen[T]) seal() string { return fmt.Sprint("gen ", g.item) }

type genPtr[T any] struct {
	*own
	item T
}

type genOver[T lib.Sealed] struct{ own }

func (genOver[T]) Dec() string { return "genOver dec" }

type S = lib.Sealed

type viaAlias struct{ S }

func (viaAlias) seal() string { return "viaAlias" }

type wider interface {
	lib.Sealed
	Extra() string
}

type full struct{ lib.V }

func (full) Extra() string { return "extra" }

type ownWider struct{ wider }

func (ownWider) seal() string { return "ownWider" }

type overHub struct{ hub.Top }

func (overHub) seal() string { return "overHub" }

type hubWide struct{ hub.Wide[int] }

type base struct{ lib.Base }

func (base) tag() string { return "main tag" }

type baseTwo struct{ *base }

func mine[T sealer](t T) string { return t.seal() }

func theirs[T lib.Sealed](t T) string { return lib.Seal(t) }

func bothOf[T interface {
	lib.Sealed
	sealer
}](t T) string {
	return t.seal() + "&" + lib.Seal(t)
}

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
		fmt.Println(name+":", lib.Seal(each), "|", lib.SealOnly(each), "|", lib.Ask(each), "|", hub.Ask(each), "|", ask(each))
	}
}

func main() {
	v := lib.V{Name: "v"}
	o := own{v}
	show("own", o, &o, own{&o}, own{&lib.Counter{}})
	show("ownPtr", ownPtr{v}, &ownPtr{v})
	show("overV", overV{v}, &overV{v})
	oc := overCounter{&lib.Counter{}}
	ocp := overCounterPtr{&lib.Counter{}}
	show("overCounter", oc, &oc, ocp, &ocp)
	fmt.Println(oc.seal(), ocp.seal(), oc.N, ocp.N, overV{v}.seal(), sealer(overV{v}).seal())
	show("levels", two{&o}, &two{&o}, three{two{&o}}, &three{two{&o}}, threeOwn{&two{&o}}, &threeOwn{&two{&o}})
	fmt.Println(two{&o}.seal(), three{two{&o}}.seal(), threeOwn{&two{&o}}.seal(), sealer(three{two{&o}}).seal())
	show("gen", gen[int]{v, 1}, &gen[string]{v, "s"}, genPtr[int]{&o, 2}, &genPtr[bool]{&o, true}, genOver[lib.V]{o}, &genOver[*lib.Counter]{o})
	fmt.Println(gen[int]{v, 1}.seal(), genPtr[int]{&o, 2}.seal(), genOver[lib.V]{o}.seal(), genOver[lib.V]{o}.Dec())
	show("alias", viaAlias{v}, &viaAlias{S: v})
	ow := ownWider{full{v}}
	show("wider", ow, &ow)
	fmt.Println(ow.seal(), ow.Extra(), wider(ow).Extra(), sealer(ow).seal())
	oh := overHub{hub.Top{Mid: &hub.Mid{Sealed: v}}}
	show("hub", oh, &oh, hubWide{hub.Wide[int]{Sealed: v, Item: 1}}, hub.Top{Mid: &hub.Mid{Sealed: v}}, hub.Wide[string]{Sealed: v})
	fmt.Println(oh.seal(), hub.Seal(oh), hub.Seal(oh.Top), hub.Seal(hubWide{hub.Wide[int]{Sealed: v}}), hub.Ask(&oh))

	fmt.Println("mine:", mine(o), mine(&o), mine(&ownPtr{v}), mine(overV{v}), mine(two{&o}), mine(gen[int]{v, 3}), mine(threeOwn{&two{&o}}))
	fmt.Println("theirs:", theirs(o), theirs(&o), theirs(ownPtr{v}), theirs(overV{v}), theirs(three{two{&o}}), theirs(gen[int]{v, 4}), theirs[lib.Sealed](oh))
	fmt.Println("both:", bothOf(o), bothOf(&o), bothOf(overV{v}), bothOf(gen[int]{v, 5}), bothOf(two{&o}))

	b := base{lib.Base{W: 2, H: 3}}
	bt := baseTwo{&b}
	fmt.Println("base:", b.tag(), bt.tag(), lib.Describe(b), lib.Describe(bt), lib.Describe(&bt), lib.Tag(b), lib.Tag(bt), lib.Tag(&bt), ask(b), ask(bt))

	bound, expr, theirBound := o.seal, own.seal, lib.Sealed(o).Dec
	fmt.Println("values:", bound(), expr(o), theirBound(), (*ownPtr).seal(&ownPtr{v}), sealer.seal(o))
	set := map[lib.Sealed]string{o: "o", overV{v}: "overV"}
	fmt.Println("set:", set[own{v}], set[overV{v}], len(set), lib.Sealed(o) == lib.Sealed(own{v}))
	switch each := lib.Sealed(o).(type) {
	case sealer:
		fmt.Println("switch:", each.seal(), lib.Seal(each.(lib.Sealed)))
	}
}
