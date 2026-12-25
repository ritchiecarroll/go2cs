// Package vallib declares a generic struct of two type parameters and a non-generic interface whose
// method names the first, so two instantiations satisfy it.
package vallib

type Point struct{ X, Y int }

type Pair[K any, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) First() K { return p.Key }

type Firster interface{ First() Point }
