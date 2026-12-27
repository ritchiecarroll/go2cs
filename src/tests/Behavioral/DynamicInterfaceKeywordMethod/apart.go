package main

import (
	"fmt"

	"go2cs/DynamicInterfaceKeywordMethod/wide"
)

type beside struct{ n int }

func (beside) Beside() string { return "beside" }

// onlyGate is this package's interface over wide's.
type onlyGate interface{ wide.Gate }

// wide's Gate from an interface of another name: a wider one, this package's own, or one for each of its methods.
type (
	overWide        struct{ wide.NamedWide }
	overWidePointer struct{ *wide.NamedWide }
	overOverWide    struct{ *overWidePointer }
	mineWide        wide.HoldsWide
	overMineWide    struct{ mineWide }

	gateBeside struct {
		*wide.Holds
		beside
	}
	onlyBeside struct {
		onlyGate
		beside
	}

	apart struct {
		wide.HoldsLocker
		wide.HoldsTitler
	}
	apartPointers struct {
		*wide.HoldsLocker
		*wide.HoldsTitler
	}
	apartNamed struct {
		wide.NamedLocker
		wide.Titler
	}
	apartMore struct {
		wide.HoldsMore
		wide.HoldsTitler
	}
	apartOwn struct {
		*wide.HoldsLocker
		beside
	}
	overApart           struct{ *apart }
	apartGeneric[T any] struct {
		apart
		v T
	}

	wideApart struct {
		wide.HoldsLocker
		wide.HoldsSealer
		*wide.HoldsTitler
		beside
	}
	wideUnsealed struct {
		wide.Unsealed
		wide.HoldsLocker
		beside
	}
)

func (apartOwn) Title() string     { return "own" }
func (wideApart) More() string     { return "apart" }
func (wideUnsealed) More() string  { return "unsealed" }
func (wideUnsealed) Title() string { return "own" }

func useOnly(g onlyGate) string { return wide.Use(g) }

func behindOthers() {
	d, o := wide.Door{N: "d"}, wide.Door{N: "o"}
	nw := wide.NamedWide{Wide: d}
	hl, hn := wide.HoldsLocker{Locker: o}, wide.HoldsTitler{Titler: d}
	w, wp, mw := overWide{nw}, overWidePointer{&nw}, mineWide{Wide: d}
	ow, om := overOverWide{&wp}, overMineWide{mw}
	gb, ob := gateBeside{&wide.Holds{Gate: d}, beside{}}, onlyBeside{d, beside{}}
	a, ap, an := apart{hl, hn}, apartPointers{&hl, &hn}, apartNamed{wide.NamedLocker{Locker: o}, d}
	am, ao := apartMore{wide.HoldsMore{HoldsLocker: hl}, hn}, apartOwn{&hl, beside{}}
	oa, ag := overApart{&a}, apartGeneric[int]{a, 1}
	wa, wu := wideApart{hl, wide.HoldsSealer{Sealer: o}, &hn, beside{}}, wideUnsealed{wide.Unsealed{Sealer: o}, hl, beside{}}

	fmt.Println(useOnly(w), "|", useOnly(&w), "|", wide.UseWide(w), "|", wide.UseWide(&w))
	fmt.Println(useOnly(wp), "|", useOnly(&wp), "|", wide.UseWide(wp), "|", wide.UseWide(&wp))
	fmt.Println(useOnly(ow), "|", useOnly(&ow), "|", wide.UseWide(ow), "|", wide.UseWide(&ow))
	fmt.Println(useOnly(mw), "|", useOnly(&mw), "|", wide.UseWide(mw), "|", wide.UseWide(&mw))
	fmt.Println(useOnly(om), "|", useOnly(&om), "|", wide.UseWide(om), "|", wide.UseWide(&om))
	fmt.Println(useOnly(gb), "|", useOnly(&gb), "|", wide.Use(gb), "|", wide.Use(&gb))
	fmt.Println(useOnly(ob), "|", useOnly(&ob), "|", wide.Use(ob), "|", wide.Use(&ob))
	fmt.Println(useOnly(a), "|", useOnly(&a), "|", wide.Use(a), "|", wide.Use(&a))
	fmt.Println(useOnly(ap), "|", useOnly(&ap), "|", wide.Use(ap), "|", wide.Use(&ap))
	fmt.Println(useOnly(an), "|", useOnly(&an), "|", wide.Use(an), "|", wide.Use(&an))
	fmt.Println(useOnly(am), "|", useOnly(&am), "|", wide.Use(am), "|", wide.Use(&am))
	fmt.Println(useOnly(ao), "|", useOnly(&ao), "|", wide.Use(ao), "|", wide.Use(&ao))
	fmt.Println(useOnly(oa), "|", useOnly(&oa), "|", wide.Use(oa), "|", wide.Use(&oa))
	fmt.Println(wide.Use(ag), "|", wide.Use(&ag))
	fmt.Println(useOnly(wa), "|", useOnly(&wa), "|", wide.UseWide(wa), "|", wide.UseWide(&wa))
	fmt.Println(useOnly(wu), "|", useOnly(&wu), "|", wide.UseWide(wu), "|", wide.UseWide(&wu))

	for i, v := range []any{w, &w, wp, &wp, ow, &ow, mw, &mw, om, &om, gb, &gb, ob, &ob, a, &a, ap, &ap, an, &an, am, &am, ao, &ao, oa, &oa, ag, &ag, wa, &wa, wu, &wu} {
		fmt.Println(i, wide.Ask(v))
	}
}
