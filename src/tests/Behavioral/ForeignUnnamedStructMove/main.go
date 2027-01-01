// ForeignUnnamedStructMove moves a struct value between a named type of one package and an unnamed struct type
// of ANOTHER, with no conversion written (ariga.io/atlas/schemahcl, which every client that ent generates imports).
//
// Go lets `lib.Span{Start: r.Start}` through, with r.Start a `pos.Pos`, because the field's type is an unnamed struct
// with the same fields. In C# the unnamed type is a type that lib's conversion declares, and a conversion operator
// is declared by one of its two types: both are another assembly's here (CS1503, CS0029). The value goes through the
// function go2cs-gen writes for two foreign types, `libꓸSpan_Start(r.Start)`, as a written conversion does.
//
// Every place that assigns is here once, both ways: a field, an assignment, a declaration with a type, an argument, a
// result, an element, a map value, a send, and a function literal's result. The operand is evaluated once, and the
// value is copied: a write to the copy does not reach the source, an array in it included, and a slice still shares.
package main

import (
	"fmt"

	"ForeignUnnamedStructMove/lib"
	pos "ForeignUnnamedStructMove/v2"
)

var calls int

func next() pos.Pos {
	calls++
	return pos.Pos{Line: 100, Column: calls}
}

// The shape of schemahcl's RangeAsPos.
func spanOf(r *pos.Range) *lib.Span {
	return &lib.Span{Name: "r", Start: r.Start, End: r.End}
}

func out(s lib.Span) pos.Pos { return s.End }

func both(s lib.Span) (pos.Pos, pos.Pos) { return s.Start, s.End }

func show(label string, p pos.Pos) { fmt.Println(label, p, p.Line) }

func count(ps ...pos.Pos) int { return len(ps) }

func main() {
	r := pos.Range{Start: pos.Pos{Line: 1, Column: 2}, End: pos.Pos{Line: 3, Column: 4}}

	// Into the unnamed type: a field, by name and by place.
	s := spanOf(&r)
	fmt.Println("fields:", s)
	fmt.Println("by place:", lib.Span{"p", r.End, r.Start})

	// An assignment, an argument, a package variable.
	s.End = pos.Pos{Line: 9, Column: 9}
	s.SetStart(r.End)
	lib.Last = r.Start
	fmt.Println("assigned:", s, lib.Last.Line, lib.Last.Column)

	// Two at once, each from the other.
	s.Start, r.Start = r.Start, s.Start
	fmt.Println("swapped:", s, r.Start)

	// Out of the unnamed type: an assignment, a declaration, an argument, a result.
	r.End = s.End
	var p pos.Pos = s.Start
	fmt.Println("out:", r.End, p, out(*s))
	show("argument:", s.End)
	show("call:", lib.Origin())
	a, b := both(*s)
	fmt.Println("results:", a, b, count(s.Start, r.End, lib.Last))

	// An element, a map value, a send, a function literal.
	list := []pos.Pos{s.Start, lib.Origin(), {Line: 5}}
	m := map[string]pos.Pos{"end": s.End}
	m["last"] = lib.Last
	ch := make(chan pos.Pos, 1)
	ch <- s.End
	get := func() pos.Pos { return s.Start }
	fmt.Println("containers:", list, m, <-ch, get())

	// A conversion that is written, and a comparison.
	fmt.Println("written:", pos.Pos(s.End), pos.Pos(lib.Origin()).Column)
	fmt.Println("equal:", s.End == r.End, r.Start == s.Start, s.Start != p)

	// The operand is evaluated once.
	s.Start = next()
	fmt.Println("once:", s, calls)

	// The value is copied: the array is the copy's own, the slice shares its elements.
	d := pos.Data{Cells: [2]int{1, 2}, Tags: []string{"a", "b"}}
	row := lib.Row{Data: d}
	d.Cells[0] = 50
	d.Tags[0] = "shared"
	fmt.Println("copy in:", row.Data.Cells, row.Data.Tags)
	var back pos.Data = row.Data
	row.Data.Cells[1] = 60
	fmt.Println("copy out:", back.Cells, d.Cells)

	// The type is the one the value moved to.
	fmt.Printf("%T %T %v\n", p, s.Start, s.Start)

	empty()
	several()
}
