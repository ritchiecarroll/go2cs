package lib

type Speaker interface{ Speak() string }

type Say struct{ S string }

func (s Say) Speak() string { return s.S }

// Wrap holds the interface, Over a struct that does.
type Wrap struct{ Speaker }
type Over struct{ Wrap }
type hidden struct{ Speaker }
type Hid struct{ hidden }

func NewHid(s string) Hid { return Hid{hidden{Say{s}}} }

type Def Wrap
type OverDef struct{ Def }
type Two interface {
	Speaker
	More() int
}
type HasTwo struct{ Two }
type DefTwo HasTwo

func (Say) More() int { return 4 }
