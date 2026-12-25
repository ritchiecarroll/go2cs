package lib

import "P3AD/pos"

type Span struct {
	Name       string
	Start, End struct{ Line, Column int }
}

var Last struct{ Line, Column int }

func Origin() struct{ Line, Column int } { return struct{ Line, Column int }{7, 8} }

func Two() (struct{ Line, Column int }, struct{ Line, Column int }) {
	return struct{ Line, Column int }{1, 2}, struct{ Line, Column int }{3, 4}
}

var Feed = make(chan struct{ Line, Column int }, 1)

var Marks = []struct{ Line, Column int }{{10, 1}, {20, 2}}

var ByName = map[string]struct{ Line, Column int }{"a": {30, 3}}

// Pt is lib's own named type with the same fields.
type Pt struct{ Line, Column int }

type Rec struct {
	Deep struct {
		Grid [2][2]int
		In   pos.Data
		Arr  [2]pos.Data
		M    map[string]int
		P    *int
		pos.Pos
	}
}

// lib moves pos's type into its own unnamed type itself.
func Of(a, b pos.Pos) Span { return Span{Name: "of", Start: a, End: b} }

func (s Span) Ends() (pos.Pos, pos.Pos) { return s.Start, s.End }
