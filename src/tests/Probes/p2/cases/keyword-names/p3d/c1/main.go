package main

import (
	"fmt"

	"example.com/probe/far"
	"example.com/probe/lib"
)

type mine lib.Holds
type overMine struct{ *mine }
type mineFar far.Far
type overMineFar struct{ *mineFar }
type overOverMine struct{ *overMine }
type mineOver overMine
type overMineOver struct{ *mineOver }
type l[T any] struct{ *lib.HoldsAsks[T] }
type mineAsks lib.HoldsAsks[int]
type m struct{ *mineAsks }
type n struct{ *lib.HoldsAlias }
type o struct {
	*mine
	*lib.Tag
}
type p struct {
	*lib.Tag
	*mineFar
}

func main() {
	d0 := lib.Door{N: "d"}
	h := lib.Holds{Gate: d0}
	mi := mine(h)
	mf := mineFar(far.Far{Holds: &h})
	om, omf := overMine{&mi}, overMineFar{&mf}
	oom, mo := overOverMine{&om}, mineOver(om)
	omo := overMineOver{&mo}
	vn := n{&lib.HoldsAlias{Door2: d0}}
	vo, vp := o{&mi, &lib.Tag{}}, p{&lib.Tag{}, &mf}
	fmt.Println(lib.Use(mi), "|", lib.Use(&mi))
	fmt.Println(lib.Use(mf), "|", lib.Use(&mf))
	fmt.Println(lib.Use(om), "|", lib.Use(&om))
	fmt.Println(lib.Use(omf), "|", lib.Use(&omf))
	fmt.Println(lib.Use(oom), "|", lib.Use(&oom))
	fmt.Println(lib.Use(mo), "|", lib.Use(&mo))
	fmt.Println(lib.Use(omo), "|", lib.Use(&omo))
	fmt.Println(lib.Use(vn), "|", lib.Use(&vn))
	fmt.Println(lib.Use(vo), "|", lib.Use(&vo))
	fmt.Println(lib.Use(vp), "|", lib.Use(&vp))
	ha := lib.HoldsAsks[int]{Asks: lib.Asker[int]{N: "a"}}
	ma := mineAsks(ha)
	vl, vm := l[int]{&ha}, m{&ma}
	fmt.Println(lib.Ask[int](vl, 1), "|", lib.Ask[int](&vl, 1))
	fmt.Println(lib.Ask[int](vm, 1), "|", lib.Ask[int](&vm, 1))
}
