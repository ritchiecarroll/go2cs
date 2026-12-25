// The new shapes: pos's named type and lib's unnamed type, with no conversion written.
package main

import (
	"fmt"

	"P3AB/lib"
	"P3AB/pos"
)

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }
func id[T any](v T) T       { return v }
func show(p pos.Pos) string { return fmt.Sprint("<", p.Line, ",", p.Column, ">") }
func named() (p pos.Pos)    { p = lib.Origin(); return }
func direct() pos.Pos       { return lib.Origin() }

func main() {
	r := pos.Range{Start: pos.Pos{Line: 1, Column: 2}, End: pos.Pos{Line: 3, Column: 4}}
	s := &lib.Span{Name: "s"}

	pp := &s.Start
	*pp = r.End
	x := lib.Origin()
	var q pos.Pos
	q = x
	var w pos.Pos = id(s.Start)
	x.Line = 99
	line(1, s.Start.Line, s.Start.Column, q, w, x.Line)

	done := make(chan string, 1)
	go func(p pos.Pos) { done <- show(p) }(s.Start)
	g := <-done
	func() {
		defer func(p pos.Pos) { g += show(p) }(lib.Origin())
	}()
	line(2, g)

	spans := []lib.Span{{Name: "a", Start: r.Start}, {"b", r.End, r.Start}}
	byName := map[string]lib.Span{"k": {Start: r.End}}
	ptr := &lib.Span{End: r.End}
	arr := [2]lib.Span{{Start: r.Start}, {End: r.End}}
	line(3, spans[0].Start.Line, spans[1].End.Column, byName["k"].Start.Line, ptr.End.Column, arr[0].Start.Column, arr[1].End.Line)

	f := show
	get := func() pos.Pos { return s.Start }
	line(4, named(), direct(), f(s.Start), get())

	ch := make(chan pos.Pos, 2)
	select {
	case ch <- s.Start:
	default:
	}
	lib.Feed <- r.Start
	var got pos.Pos = <-lib.Feed
	line(5, <-ch, got)

	var a any = s.Start
	_, isPos := a.(pos.Pos)
	var a2 any = q
	_, isPos2 := a2.(pos.Pos)
	line(6, isPos, isPos2, fmt.Sprintf("%T %T", a, a2))

	n := 1
	d := pos.Deep{Grid: [2][2]int{{1, 2}, {3, 4}}, In: pos.Data{Cells: [2]int{5, 6}, Tags: []string{"t"}}, M: map[string]int{"m": 1}, P: &n, Pos: pos.Pos{Line: 7, Column: 8}}
	d.Arr[1].Cells[0] = 9
	rec := lib.Rec{Deep: d}
	d.Grid[0][0] = 100
	d.In.Cells[0] = 200
	d.Arr[1].Cells[0] = 300
	d.In.Tags[0] = "shared"
	d.M["m"] = 2
	*d.P = 3
	d.Line = 400
	line(7, rec.Deep.Grid, rec.Deep.In.Cells, rec.Deep.Arr[1].Cells, rec.Deep.In.Tags, rec.Deep.M["m"], *rec.Deep.P, rec.Deep.Line, rec.Deep.Pos)
	var out pos.Deep = rec.Deep
	rec.Deep.Grid[1][1] = 500
	rec.Deep.In.Cells[1] = 600
	rec.Deep.Arr[0].Cells[1] = 650
	rec.Deep.Column = 700
	line(8, out.Grid, out.In.Cells, out.Arr[0].Cells, out.Column, out.Pos, d.Grid[1][1])

	pt := lib.Pt{Line: 11, Column: 12}
	s.End = pt
	var pt2 lib.Pt = s.Start
	lib.Last = pt
	line(9, s.End.Line, pt2, lib.Last.Column, pt == s.End)
}
