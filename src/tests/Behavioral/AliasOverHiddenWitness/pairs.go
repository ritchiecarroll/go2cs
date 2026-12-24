package main

import (
	"fmt"

	"AliasOverHiddenWitness/lib"
)

// This package's own constraints and generics, over hidden types of lib that its aliases name.

type shower interface{ Show() string }

type setter[T any] interface {
	*T
	Set(string)
}

type box[T shower] struct{ v T }

func (b *box[T]) get() string { return b.v.Show() }

func parse[T any, PT setter[T]](s string) T {
	var t T
	PT(&t).Set(s)
	return t
}

func each[T shower](xs ...T) string {
	out := ""
	for _, x := range xs {
		out += x.Show() + ";"
	}
	return out
}

func pick[T shower](m map[string]T, k string) string { return m[k].Show() }

func pairs() {
	g := parse[lib.Gauge]("42")
	fmt.Println(each(g, g), each(lib.NewGauge(7)))

	b, p := &box[lib.Gauge]{g}, &box[*lib.Gauge]{&g}
	p.v.Set("5")
	fmt.Println(b.get(), p.get(), g.Show())

	fmt.Println(pick(lib.DefaultLevels(), "a"))
}
