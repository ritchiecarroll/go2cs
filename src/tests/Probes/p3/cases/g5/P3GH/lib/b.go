package lib

import (
	"fmt"

	"P3GH/mk"
)

// No file of this package imports two/stats; a.go imports one/stats under the same name.
type wrapped struct {
	mk.Conn
	n int
}

func (w *wrapped) Close() string { w.n++; return "wrapped" }

type held struct{ mk.Holder }
type heldPtr struct{ *mk.Holder }

type recorder interface{ Count() int }
type local int
type mine struct{ V int }

func B() {
	w := &wrapped{mk.New(), 1}
	var c mk.Conn = w
	f, r := c.Pair()
	fmt.Println("conn:", c.Recorder().Count(), c.Take(mk.NewGauge(), 1, 2), len(c.Many()), len(c.Table()),
		c.Fn()(mk.NewGauge()).Count(), f, r.Count(), c.Boxed().V, c.Arr()[1], cap(c.Ch()),
		c.Named()(mk.NewGauge()).Count(), c.Close(), w.n)
	fmt.Println("direct:", w.Recorder().Count(), w.Many()[0], w.Table()["a"].V)
	h := held{mk.Holder{G: mk.NewGauge()}}
	h.Set(mk.NewGauge())
	hp := heldPtr{&mk.Holder{}}
	hp.Set(mk.NewGauge())
	fmt.Println("held:", h.Get(), hp.Get().V)
	var s fmt.Stringer = mk.NewGauge()
	var rc recorder = mk.Rec()
	var rf recorder = mk.NewFixed()
	g := mk.NewGauge()
	g.Bump()
	var sp fmt.Stringer = &g
	fmt.Println("records:", s, rc.Count(), rf.Count(), sp, local(mk.NewFixed()), int(mk.NewFixed()), mine(mk.NewGauge()).V)
}
