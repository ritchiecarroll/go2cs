// Package lib has fields, parameters and results of unnamed struct types.
package lib

import "fmt"

// Span's two ends are one unnamed struct type (ariga.io/atlas's schema.Pos).
type Span struct {
	Name       string
	Start, End struct{ Line, Column int }
}

func (s *Span) SetStart(at struct{ Line, Column int }) *Span {
	s.Start = at
	return s
}

func (s Span) String() string {
	return fmt.Sprintf("%s:%d:%d-%d:%d", s.Name, s.Start.Line, s.Start.Column, s.End.Line, s.End.Column)
}

// Last is a package variable of the unnamed type.
var Last struct{ Line, Column int }

// Origin returns the unnamed type.
func Origin() struct{ Line, Column int } { return struct{ Line, Column int }{7, 8} }

// Row's cells are an array and a slice inside an unnamed struct.
type Row struct {
	Data struct {
		Cells [2]int
		Tags  []string
	}
}
