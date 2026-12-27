// Package geom declares aliases of unnamed types. The package that holds a store.Surface by its type does not import it.
package geom

type Point = struct{ X, Y int }

type Shape = interface{ Area() int }

type Path = []struct{ Step int }

type mark = struct{ Tag string }

// Mark is an alias of an alias.
type Mark = mark
