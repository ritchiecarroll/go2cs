// Package alt declares aliases of the types of geom: one names geom's alias, one writes the same struct again.
package alt

import "WitnessFuncMapTypes/geom"

type Spot = geom.Point

type Same = struct{ X, Y int }

func Swap(p geom.Point) Same { return Same{p.Y, p.X} }
