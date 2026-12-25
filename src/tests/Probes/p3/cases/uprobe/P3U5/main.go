// Review probe: two other packages' unexported seal in one struct, with and without the struct's own.
package main

import (
	"fmt"

	"go2cs/P3U5/hub"
	"go2cs/P3U5/lib"
)

type sealer interface{ seal() string }

type dual struct {
	lib.Sealed
	hub.Sealer
}

type dualOwn struct {
	lib.Sealed
	hub.Sealer
}

func (dualOwn) seal() string { return "dualOwn" }

type dualOwnPtr struct {
	lib.Sealed
	hub.Sealer
}

func (*dualOwnPtr) seal() string { return "dualOwnPtr" }

type dualStruct struct {
	*lib.Counter
	hub.Thing
}

type dualStructOwn struct {
	*lib.Counter
	hub.Thing
}

func (dualStructOwn) seal() string { return "dualStructOwn" }

type mixed struct {
	lib.Sealed
	hub.Thing
}

type mixedBack struct {
	lib.V
	hub.Sealer
}

type inDual struct{ *dual }

type inDualOwn struct{ dualOwn }

type overDual struct{ hub.Dual }

type overDualOwn struct{ hub.Dual }

func (overDualOwn) seal() string { return "overDualOwn" }

type genDual[T any] struct {
	lib.Sealed
	hub.Sealer
	item T
}

type only struct {
	lib.Only
	hub.Sealer
}

func mine[T sealer](t T) string { return t.seal() }

func theirs[T lib.Sealed](t T) string { return lib.Seal(t) }

func hubs[T hub.Sealer](t T) string { return hub.Seal(t) }

func ask(value any) string {
	if s, ok := value.(sealer); ok {
		return s.seal()
	}
	return "no"
}

func show(name string, values ...any) {
	for _, each := range values {
		fmt.Println(name+":", lib.Ask(each), "|", hub.Ask(each), "|", ask(each))
	}
}

func main() {
	v := lib.V{Name: "v"}
	t := hub.Thing{Name: "t"}
	d := dual{v, t}
	show("dual", d, &d, dual{&lib.Counter{}, t})
	fmt.Println(lib.Seal(d), hub.Seal(d), lib.Seal(&d), hub.Seal(&d), theirs(d), hubs(d))
	do := dualOwn{v, t}
	show("dualOwn", do, &do)
	fmt.Println(do.seal(), lib.Seal(do), hub.Seal(do), mine(do), theirs(do), hubs(do), sealer(do).seal(), lib.Sealed(do).Dec())
	dp := dualOwnPtr{v, t}
	show("dualOwnPtr", dp, &dp)
	fmt.Println(dp.seal(), lib.Seal(dp), hub.Seal(dp), lib.Seal(&dp), hub.Seal(&dp), mine(&dp))
	ds := dualStruct{&lib.Counter{}, t}
	show("dualStruct", ds, &ds)
	fmt.Println(lib.Seal(ds), hub.Seal(ds), ds.N, ds.Name)
	dso := dualStructOwn{&lib.Counter{}, t}
	show("dualStructOwn", dso, &dso)
	fmt.Println(dso.seal(), lib.Seal(dso), hub.Seal(dso), dso.N)
	m := mixed{v, t}
	mb := mixedBack{v, t}
	show("mixed", m, &m, mb, &mb)
	fmt.Println(lib.Seal(m), hub.Seal(m), lib.Seal(mb), hub.Seal(mb), lib.SealOnly(m), lib.SealOnly(mb))
	show("levels", inDual{&d}, &inDual{&d}, inDualOwn{do}, &inDualOwn{do})
	fmt.Println(lib.Seal(inDual{&d}), hub.Seal(inDual{&d}), inDualOwn{do}.seal(), lib.Seal(inDualOwn{do}), hub.Seal(inDualOwn{do}))
	od := overDual{hub.Dual{Sealed: v, Thing: t}}
	odo := overDualOwn{hub.Dual{Sealed: v, Thing: t}}
	show("overDual", od, &od, odo, &odo, od.Dual, &od.Dual)
	fmt.Println(lib.Seal(od), hub.Seal(od), odo.seal(), lib.Seal(odo), hub.Seal(odo), hub.Seal(od.Dual), lib.Seal(od.Dual))
	g := genDual[int]{v, t, 1}
	show("gen", g, &g, genDual[string]{&lib.Counter{}, t, "s"})
	fmt.Println(lib.Seal(g), hub.Seal(g), theirs(g), hubs(g))
	o := only{v, t}
	show("only", o, &o)
	fmt.Println(lib.SealOnly(o), hub.Seal(o))
	set := map[any]string{d: "d", do: "do"}
	fmt.Println(set[dual{v, t}], set[dualOwn{v, t}], len(set))
}
