// Places that assign without a slot of their own.
package main

import (
	"fmt"

	"P3AC/lib"
	"P3AC/pos"
)

func two() (pos.Pos, pos.Pos) { return lib.Two() }

func main() {
	r := pos.Pos{Line: 1, Column: 2}
	s := lib.Span{Start: r}
	var p pos.Pos
	sum := 0
	for _, p = range lib.Marks {
		sum += p.Line
	}
	var ok bool
	p, ok = lib.ByName["a"]
	ps := append([]pos.Pos{}, lib.Origin())
	us := append(lib.Marks, r)
	hit := false
	switch s.Start {
	case r:
		hit = true
	}
	var c, d pos.Pos = lib.Two()
	e, f := two()
	fmt.Println(sum, p, ok, ps, len(us), us[2].Line, hit, c, d, e, f)
}
