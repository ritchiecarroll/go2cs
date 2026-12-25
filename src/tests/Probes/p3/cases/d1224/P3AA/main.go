// Controls: main's own named type, lib's own moves, written conversions, unnamed to unnamed.
package main

import (
	"fmt"

	"P3AA/lib"
	"P3AA/pos"
)

type mine struct{ Line, Column int }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func main() {
	m := mine{1, 2}
	s := lib.Span{Name: "m", Start: m}
	s.End = mine{3, 4}
	var back mine = s.End
	m.Line = 9
	line(1, s.Start.Line, s.End.Column, back, m)

	o := lib.Of(pos.Pos{Line: 5, Column: 6}, pos.Pos{Line: 7, Column: 8})
	a, b := o.Ends()
	line(2, o.Start.Line, o.End.Column, a, b)

	p := pos.Pos(o.End)
	q := pos.Pos(lib.Origin())
	line(3, p, q, p.Line)

	x := lib.Origin()
	s.Start = x
	x.Line = 70
	lib.Last = s.Start
	y := lib.Last
	y.Column = 80
	line(4, s.Start.Line, lib.Last.Column, x.Line, y.Column)

	line(5, s.End == mine{3, 4}, mine{7, 8} == s.Start, s.Start == lib.Origin())
}
