package main

import (
	"fmt"
	"unsafe"

	"example.com/dpf/lib"
)

type info struct{ name string }

// s holds a reference; d is a defined type over it, and e over d.
type s struct {
	x int
	p *info
}
type d s
type e d

// g is generic, gd a defined type over an instance of it.
type g[T any] struct{ v T }
type gd g[string]

// hs embeds s by value; h embeds d, so x is promoted through the defined type.
type hs struct {
	s
	name string
}
type h struct {
	d
	name string
}

// The protobuf shape: a message whose first field is a state struct, read as a defined type over that struct.
type state struct{ mi *info }
type stateView state
type msg struct {
	st   state
	name string
}

// ld is a defined type of this package over a FOREIGN struct.
type ld lib.S

// inner is embedded by value in outer; od is a defined type over outer, so x is promoted through od's embed.
type inner struct {
	y int
	q *info
}
type outer struct {
	inner
	z int
}
type od outer

var _ = od{}

func main() {
	lv2 := lib.S{X: 7}
	pl := (*ld)(unsafe.Pointer(&lv2))
	pl.X *= 2
	fmt.Println("ld", lv2.X, pl.X)


	sv := s{x: 1}
	pd := (*d)(unsafe.Pointer(&sv))
	pd.x += 10
	pd.p = &info{"i"}
	fmt.Println("d", sv.x, sv.p.name, pd.x)

	pe := (*e)(unsafe.Pointer(&sv))
	pe.x *= 3
	fmt.Println("e", sv.x, pe.p.name)

	gv := g[string]{v: "g"}
	pg := (*gd)(unsafe.Pointer(&gv))
	pg.v += "!"
	fmt.Println("gd", gv.v, pg.v)

	hv := hs{s{x: 4}, "h"}
	ph := (*h)(unsafe.Pointer(&hv))
	ph.x = 40
	fmt.Println("h", hv.x, ph.x, ph.name)

	lv := lib.S{X: 5}
	pf := (*lib.D)(unsafe.Pointer(&lv))
	pf.X++
	fmt.Println("foreign", lv.X, pf.X)

	m := &msg{name: "m"}
	ps := (*stateView)(unsafe.Pointer(m))
	ps.mi = &info{"mi"}
	fmt.Println("state", m.st.mi.name, ps.mi.name)
}
