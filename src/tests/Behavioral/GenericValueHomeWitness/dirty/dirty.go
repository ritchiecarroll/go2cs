// Package dirty declares a generic constraint and value types whose methods settle it only at the value type itself.
package dirty

import (
	"maps"
	"slices"
)

type Cloneable[T any] interface{ Clone() T }

type CloneableMap[K comparable, V any] map[K]V

func (m CloneableMap[K, V]) Clone() CloneableMap[K, V] { return maps.Clone(m) }

// List's method answers a slice of its type parameter.
type List[E any] struct{ Elems []E }

func (l List[E]) Clone() []E { return slices.Clone(l.Elems) }

type Map[K comparable, V Cloneable[V]] struct {
	base  map[K]V
	dirty map[K]V
}

func NewMap[K comparable, V Cloneable[V]](base map[K]V) *Map[K, V] {
	return &Map[K, V]{base: base, dirty: map[K]V{}}
}

func (d *Map[K, V]) Get(k K) (V, bool) {
	if v, ok := d.dirty[k]; ok {
		return v, true
	}
	v, ok := d.base[k]
	return v, ok
}

func (d *Map[K, V]) Change(k K, apply func(V)) {
	v, ok := d.dirty[k]
	if !ok {
		v = d.base[k].Clone()
		d.dirty[k] = v
	}
	apply(v)
}

// Holder's U is the result type, which List's method settles at []E.
type Holder[T Cloneable[U], U any] struct{ V T }

func (h Holder[T, U]) Copy() U { return h.V.Clone() }

// The package's own instantiations, which importers name too.
var Shared = NewMap(map[string]CloneableMap[string, int]{"a": {"x": 1}})

func Default() *Map[string, CloneableMap[string, int]] { return Shared }

func Lists() Holder[List[int], []int] { return Holder[List[int], []int]{List[int]{[]int{1, 2}}} }

type Marker[U any] interface{ Name() string }

type Tag string

func (t Tag) Name() string { return "tag " + string(t) }

// Marked's constraint names its parameter in no method.
type Marked[T Marker[U], U any] struct {
	V T
	U U
}

func (m Marked[T, U]) Name() string { return m.V.Name() }

func Tagged() Marked[Tag, int] { return Marked[Tag, int]{V: "home", U: 1} }
