// An unexported method of another package promoted from an embedded interface, with pointer cycles between the embeds.
package main

import (
	"fmt"

	"pp2/lib"
)

type (
	cycA struct {
		*cycB
		lib.HoldsLocker
		lib.HoldsTitler
	}
	cycB struct{ *cycA }

	pair1 struct {
		*pair2
		lib.Locker
	}
	pair2 struct {
		*pair1
		lib.Titler
	}

	self struct {
		*self
		lib.HoldsSealer
	}

	c1 struct {
		*c2
		*c3
	}
	c2 struct {
		*c1
		*c3
	}
	c3 struct {
		*c1
		*c2
		d1
	}
	d1 struct{ d2 }
	d2 struct{ d3 }
	d3 struct{ d4 }
	d4 struct{ d5 }
	d5 struct{ d6 }
	d6 struct{ lib.HoldsGate }

	ring1 struct{ *ring2 }
	ring2 struct{ *ring3 }
	ring3 struct {
		*ring1
		lib.Sealed
	}
)

func both(label string, v, p any) {
	fmt.Println(label+":", lib.Ask(v), "|", lib.Ask(p))
}

func main() {
	d, o := lib.Door{N: "d"}, lib.Door{N: "o"}
	a := &cycA{nil, lib.HoldsLocker{Locker: o}, lib.HoldsTitler{Titler: d}}
	b := &cycB{a}
	a.cycB = b
	both("01 cycA", *a, a)
	both("02 cycB", *b, b)
	p1 := &pair1{nil, o}
	p2 := &pair2{p1, d}
	p1.pair2 = p2
	both("03 pair1", *p1, p1)
	both("04 pair2", *p2, p2)
	s := &self{nil, lib.HoldsSealer{Sealer: d}}
	s.self = s
	both("05 self", *s, s)
	x3 := &c3{d1: d1{d2{d3{d4{d5{d6{lib.HoldsGate{Gate: d}}}}}}}}
	x1 := &c1{nil, x3}
	x2 := &c2{x1, x3}
	x1.c2, x3.c1, x3.c2 = x2, x1, x2
	both("06 c1", *x1, x1)
	both("07 c2", *x2, x2)
	both("08 c3", *x3, x3)
	r3 := &ring3{nil, lib.CountingMark{}}
	r2 := &ring2{r3}
	r1 := &ring1{r2}
	r3.ring1 = r1
	both("09 ring1", *r1, r1)
	both("10 ring3", *r3, r3)
	var zb cycB
	var z1 c1
	var zr ring1
	both("11 cycB, a nil pointer", zb, &zb)
	both("12 c1, nil pointers", z1, &z1)
	both("13 ring1, a nil pointer", zr, &zr)
	fmt.Println("14 static:", lib.Use(a), "|", lib.Use(b), "|", lib.Use(*p1), "|", lib.Use(p2), "|", lib.Seal(s), "|", lib.Use(x1), "|", lib.Use(*x2), "|", lib.IsSealed(r1), "|", lib.Lock(x3))
}
