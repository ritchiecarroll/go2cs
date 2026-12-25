package main

import (
	"fmt"

	"P3N2G/lib"
)

// Counter is named like the foreign type it embeds by pointer; wrap2 reaches it through a pointer.
type Counter struct{ *lib.Counter }

type wrap2 struct{ *Counter }

type gpoint[T any] struct{ v []T }

func (g *gpoint[T]) Add(v T) { g.v = append(g.v, v) }

type gouter[T any] struct{ *gpoint[T] }

type boxed struct{ *lib.Box[int] }

type lock struct{ n int }

func (l *lock) Bump(d int) { l.n += d }

type locked struct{ *lock }

func twoHopSameName(w wrap2) { defer w.Add(1) }

func genericFunc[T any](g gouter[T], v T) { defer g.Add(v) }

func foreignGeneric(b boxed) { defer b.Put(3) }

func keyword(l locked) { defer l.Bump(4) }

func main() {
	w := wrap2{&Counter{&lib.Counter{}}}
	twoHopSameName(w)
	g := gouter[string]{&gpoint[string]{}}
	genericFunc(g, "s")
	b := boxed{&lib.Box[int]{}}
	foreignGeneric(b)
	l := locked{&lock{}}
	keyword(l)
	fmt.Println(w.N, g.v, b.Box.Items, l.n)
}
