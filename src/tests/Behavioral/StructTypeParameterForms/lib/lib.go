// Package lib declares constraints over struct types that package main writes nowhere.
package lib

import "time"

type XY interface{ ~struct{ X, Y int } }
type Pt struct{ X, Y int }
type Vec Pt
type Either interface{ Pt | Vec }
type Named struct {
	I interface{ Name() string }
	S struct{ N int }
	L []struct{ N int }
}
type Grid struct{ Cells [3]int }

func Make[T ~struct{ X, Y int }](x int) T { return T{Y: x} }

// Copy copies the array twice.
func Copy[T ~struct{ Cells [3]int }](v T) T {
	g := Grid(v)
	g.Cells[0]++
	return T(g)
}

type When interface {
	~struct {
		T time.Duration
		G map[string]Grid
		I interface{ Name() string }
	}
}
type Event struct {
	T time.Duration
	G map[string]Grid
	I interface{ Name() string }
}
type Keyed[K comparable] interface{ ~struct{ K K } }
type KeyOf[K comparable] struct{ K K }
