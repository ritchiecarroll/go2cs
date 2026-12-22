// Package flow has the shape of golang.org/x/tools/internal/flow: an exported lattice over another one, whose methods
// take the element lattice's methods as values.
package flow

import "maps"

// Semilattice is the constraint of the element lattice.
type Semilattice[E any] interface {
	Ident() E
	Equals(a, b E) bool
	Merge(a, b E) E
}

// MapLattice lifts an element lattice to maps.
type MapLattice[K comparable, E any, L Semilattice[E]] struct{ l L }

// Over makes the map lattice of l.
func Over[K comparable, E any, L Semilattice[E]](l L) MapLattice[K, E, L] {
	return MapLattice[K, E, L]{l: l}
}

// Equals compares two maps by the element lattice's own Equals.
func (m MapLattice[K, E, L]) Equals(a, b map[K]E) bool { return maps.EqualFunc(a, b, m.l.Equals) }

// Merge returns the element merge.
func (m *MapLattice[K, E, L]) Merge() func(a, b E) E { return m.l.Merge }

// Replace replaces the element lattice.
func (m *MapLattice[K, E, L]) Replace(l L) { m.l = l }

// Highest is a lattice of ints whose bottom is 0.
type Highest struct{}

func (Highest) Ident() int           { return 0 }
func (Highest) Equals(a, b int) bool { return max(a, 0) == max(b, 0) }
func (Highest) Merge(a, b int) int   { return max(a, b, 0) }

// Scores names an instantiation, its witness with it.
type Scores = MapLattice[string, int, Highest]

// SameScores compares two maps as Scores does.
func SameScores(a, b map[string]int) bool {
	var scores Scores
	return scores.Equals(a, b)
}

// Slot is a value with methods a caller reads through func values.
type Slot interface {
	Name() string
	Log(sep string, parts ...int) (string, int)
}

// Names takes the methods in a slice and in a map.
func Names[T Slot](slots []T) ([]func() string, map[int]func(string, ...int) (string, int)) {
	var names []func() string
	logs := map[int]func(string, ...int) (string, int){}

	for i, slot := range slots {
		names = append(names, slot.Name)
		logs[i] = slots[i].Log
	}

	return names, logs
}
