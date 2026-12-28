// Generic structs that have the method from an embed of another package.
package main

import (
	"fmt"

	"UnnamedConstraintParameter/base"
	"UnnamedConstraintParameter/lib"
	"UnnamedConstraintParameter/mid"
)

type EmbA[E any] struct {
	base.Tag
	E E
}
type EmbB[E any] struct {
	*base.PTag
	E E
}
type EmbC[E any] struct{ base.G[E] }
type EmbD[E any] struct{ *base.PG[E] }
type EmbF[E any] struct {
	base.Namer
	E E
}
type EmbG[E any] struct {
	base.Deep
	E E
}
type EmbH[E any] struct {
	base.PTag
	E E
}
type EmbI[E any] struct {
	base.Num
	E E
}
type EmbJ[E any] struct{ EmbA[E] }

func try(f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println("panic", e)
		}
	}()
	fmt.Println(f())
}

func embeds() {
	t := base.Tag{S: "t"}
	pt := &base.PTag{S: "pt"}
	try(func() string { return lib.NameOf(EmbA[int]{t, 1}, "s") })
	try(func() string { return lib.NameOf(EmbB[int]{pt, 1}, "s") })
	try(func() string { return lib.NameOf(EmbC[int]{base.G[int]{1}}, "s") })
	try(func() string { return lib.NameOf(EmbD[int]{&base.PG[int]{1}}, "s") })
	try(func() string { return lib.NameOf(EmbF[int]{t, 1}, "s") })
	try(func() string { return lib.NameOf(EmbG[int]{base.Deep{t}, 1}, "s") })
	try(func() string { return lib.NameOf(&EmbH[int]{*pt, 1}, "s") })
	try(func() string { return lib.NameOf(EmbI[int]{4, 1}, "s") })
	try(func() string { return lib.NameOf(EmbJ[int]{EmbA[int]{t, 1}}, "s") })
	try(func() string { return lib.NameOf(mid.Far[int]{t, 1}, "s") })
	try(func() string { return lib.NameOf(mid.FarG[int]{base.G[int]{1}}, "s") })
	try(func() string { return lib.NameOf(mid.FarN[int]{t, 1}, "s") })
	try(func() string { return lib.NameOf(&EmbA[int]{t, 1}, "s") })
	try(func() string { return lib.NameOf(&EmbB[int]{pt, 1}, "s") })
	try(func() string { return lib.NameOf(&EmbF[int]{t, 1}, "s") })
	try(func() string { return lib.NameOf(&mid.Far[int]{t, 1}, "s") })

	f := HidF[int]{base.NewHid("f"), 1}
	l := HidL[int]{base.NewLow("l"), 1}
	p := HidP[int]{base.NewPLow("p"), 1}
	m := HidM{base.NewHid("m")}
	fmt.Println(NameOf[HidF[int], string](f, "s"), NameOf[HidL[int], string](l, "s"), NameOf[HidP[int], string](p, "s"), NameOf(m, "s"))
	fmt.Println(lib.NameOf(f, 1), lib.NameOf(&f, 1), NameOf(&f, 1), lib.NameOf(l, 1), lib.NameOf(p, 1), lib.NameOf(m, 1))
	fmt.Println(lib.NameOf(l, "s"), lib.NameOf(p, "s"), lib.NameOf(m, "s"), lib.NameOf(&l, 1), lib.NameOf(&p, "s"), lib.NameOf(&m, 1))
	mf := mid.FarHid[int]{base.NewHid("mf"), 1}
	ml := mid.FarLow[int]{base.NewLow("ml"), 1}
	ff := mid.FarFar[int]{mf}
	fmt.Println(lib.NameOf(mf, 1), lib.NameOf(mf, "s"), lib.NameOf(&mf, "s"), NameOf(mf, 1), NameOf(&mf, "s"))
	fmt.Println(lib.NameOf(ml, 1), lib.NameOf(ml, "s"), lib.NameOf(&ml, "s"), NameOf(ml, 1), NameOf(&ml, "s"))
	fmt.Println(lib.NameOf(ff, 1), lib.NameOf(&ff, "s"), lib.New(ff, 1).Say(), lib.New(&ff, 1).Say())
}

// base hides the interface, or the struct, that has the method.
type HidF[E any] struct {
	base.Hid
	E E
}
type HidL[E any] struct {
	base.Low
	E E
}
type HidP[E any] struct {
	base.PLow
	E E
}
type HidM struct{ base.Hid }
