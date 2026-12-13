// Package clock declares non-generic structs whose VALUE methods satisfy closed instantiations of generic
// interfaces declared elsewhere, so every conversion below takes a value adapter.
package clock

type ID int

type Real struct{ N int }

func (r Real) Now() int     { return r.N }
func (r Real) Name() string { return "real" }

type Label struct{ S string }

func (l Label) Now() string { return l.S }

type Stamp struct{ V int }

func (s Stamp) Now() ID { return ID(s.V) }
