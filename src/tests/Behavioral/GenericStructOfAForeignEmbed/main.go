// A generic struct has the method of a constraint only from a struct of another package that it embeds, and goes, by value and by
// pointer, into that package's generic functions and types: directly, two embeds down, through a pointer, from a generic struct and
// from an embed of this package's own.
package main

import (
	"fmt"

	"GenericStructOfAForeignEmbed/lib"
)

type direct[T any] struct {
	lib.Base
	v T
}
type deep[T any] struct {
	lib.Mid
	v T
}
type linked[T any] struct {
	*lib.Counter
	v T
}
type counted[T any] struct {
	lib.Counter
	v T
}
type held[T any] struct {
	lib.Holder[T]
	v []T
}
type own[T any] struct{ direct[T] }

func all[N lib.Named](name string, a, b N) {
	ns := []N{a, b}
	s := &lib.Shelf[N]{}
	s.Put(b)
	fmt.Println(name, lib.Show(ns), lib.Many(ns...), lib.Many(b, a), s.Text(), lib.Loop(ns, func(i int) { ns[i] = b }))
}

func main() {
	d := []direct[int]{{lib.Base{N: 1}, 5}, {lib.Base{N: 2}, 6}}
	fmt.Println(lib.Show(d), lib.Many(d...), lib.Loop(d, func(i int) { d[i].N += 10 }), d[1].N)
	p := []*direct[string]{{Base: lib.Base{N: 3}}, {Base: lib.Base{N: 4}}}
	fmt.Println(lib.Show(p), lib.Many(p...), lib.Loop(p, func(i int) { p[1] = p[0] }))

	all("direct", d[0], d[1])
	all("pointer", p[0], &direct[string]{Base: lib.Base{N: 8}})
	all("deep", deep[int]{Mid: lib.Mid{Base: lib.Base{N: 1}}}, deep[int]{Mid: lib.Mid{Base: lib.Base{N: 2}}})
	all("linked", linked[bool]{Counter: &lib.Counter{}}, linked[bool]{Counter: &lib.Counter{N: 50}})
	all("counted", &counted[bool]{}, &counted[bool]{Counter: lib.Counter{N: 50}})
	all("held", held[string]{Holder: lib.Holder[string]{V: "x"}}, held[string]{Holder: lib.Holder[string]{V: "y"}})
	all("own", own[int]{d[0]}, own[int]{d[1]})
	all("of itself", direct[direct[int]]{Base: lib.Base{N: 7}}, direct[direct[int]]{Base: lib.Base{N: 9}, v: d[0]})
}
