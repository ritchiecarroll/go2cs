// Package clock declares the values that main first stores in ifc.Getter instantiations.
package clock

type ID int

type Real struct{ V int }

func (r Real) Get() int     { return r.V }
func (r Real) Name() string { return "real" }

type Text struct{ S string }

func (t Text) Get() string  { return t.S }
func (t Text) Name() string { return "text" }

type Stamp struct{ V int }

func (s Stamp) Get() ID      { return ID(s.V) }
func (s Stamp) Name() string { return "stamp" }
