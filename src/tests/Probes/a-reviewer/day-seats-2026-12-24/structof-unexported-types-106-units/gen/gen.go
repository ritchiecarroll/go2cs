// Package gen declares a type named gen with methods of its own over the ones it promotes.
package gen

import (
	"fmt"

	"ps1/gen/sub"
	"ps1/parts"
)

type gen[T any] struct {
	parts.GBase[T]
	sets int
}

func (g gen[T]) Name() string { return "gen " + g.GBase.Name() + sub.Suffix() }
func (g *gen[E]) Set(v E)     { g.sets++; g.GBase.Set(v) }

type pair[K comparable, V any] struct {
	gen[V]
	key K
}

func New[T any](v T) parts.Setter[T] { return &gen[T]{GBase: parts.GBase[T]{V: v}} }

func Run() []string {
	var out []string
	add := func(a ...any) { out = append(out, fmt.Sprint(a...)) }
	g := gen[int]{GBase: parts.GBase[int]{V: 5}}
	g.Set(6)
	var h parts.Holder[int] = g
	var s parts.Setter[int] = &g
	s.Set(7)
	add(g.Name(), "|", h.Name(), h.Get(), "|", s.Name(), s.Get(), "|", g.Get(), g.sets, "|", parts.Held[int](g), "|", parts.Held[int](&g), "|", g.GBase.Name())
	gs := gen[string]{GBase: parts.GBase[string]{V: "v"}}
	var hs parts.Holder[string] = &gs
	gs.Set("w")
	_, isSetter := any(gs).(parts.Setter[string])
	_, isPtrSetter := any(&gs).(parts.Setter[string])
	_, wrong := any(&gs).(parts.Setter[int])
	add(hs.Name(), hs.Get(), "|", isSetter, isPtrSetter, wrong, "|", fmt.Sprintf("%T", gs))
	p := pair[string, float64]{gen[float64]{GBase: parts.GBase[float64]{V: 1.5}}, "k"}
	var ps parts.Setter[float64] = &p
	ps.Set(2.5)
	add(p.Name(), "|", ps.Name(), ps.Get(), "|", p.sets, p.key, "|", parts.Held[float64](p))
	return out
}
