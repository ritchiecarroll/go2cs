package main

import (
	"fmt"

	"PromotedThroughHiddenEmbed/codec"
)

// A method expression of a pointer method that an unexported embedded pointer of another package gives a struct of this
// package: T.Turn takes the struct itself, since the pointer is in it.
type panel struct {
	codec.Gauge
	id int
}

type desk struct{ panel }

type clock struct{ *codec.Dial }

type rack[T any] struct {
	codec.Dial
	v T
}

type local codec.Gauge

func turned(f func(panel, int) int, p panel) int { return f(p, 1) }

func rackTurn[T any](r rack[T]) int { return rack[T].Turn(r, 7) }

func expressions() {
	p := panel{codec.NewGauge(10), 1}
	fmt.Println(panel.Turn(p, 1), panel.Read(p), (*panel).Turn(&p, 1), (*panel).Read(&p))
	d := desk{panel{codec.NewGauge(20), 2}}
	fmt.Println(desk.Turn(d, 1), desk.Read(d), (*desk).Turn(&d, 1), (*desk).Read(&d))
	dial := codec.NewDial(30)
	c := clock{&dial}
	fmt.Println(clock.Turn(c, 1), clock.Read(c), (*clock).Turn(&c, 1), (*clock).Read(&c))
	r := rack[string]{codec.NewDial(40), "r"}
	fmt.Println(rack[string].Turn(r, 1), rack[string].Read(r), (*rack[string]).Turn(&r, 1), rackTurn(r))
	l := local(codec.NewGauge(50))
	fmt.Println(local.Turn(l, 1), (*local).Turn(&l, 1))
	fmt.Println(codec.Gauge.Turn(p.Gauge, 1), codec.Dial.Turn(dial, 1), (*codec.Dial).Turn(&dial, 1))

	turn, both, reset, counter := panel.Turn, desk.Both, panel.Reset, desk.Counter
	fmt.Println(turn(p, 5), turned(panel.Turn, p))
	fmt.Println(both(d))
	next := counter(d)
	next()
	fmt.Println(next(), d.Read())
	reset(p)
	fmt.Println(p.Read())

	func() {
		defer panel.Turn(p, 100)
		p = panel{codec.NewGauge(60), 3}
	}()
	defer func() { fmt.Println("empty:", recover() != nil, p.Read()) }()
	panel.Turn(panel{}, 1)
}
