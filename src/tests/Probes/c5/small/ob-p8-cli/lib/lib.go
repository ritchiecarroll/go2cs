package lib

type Str struct{ S string }
type Decoder interface{ Dec() string }
type Base struct{}

func (Base) Dec() string { return "base" }

type Imp struct{}

func (Imp) Dec() string { return "imp" }

type held struct{ Decoder }
type Held struct{ held }

func NewHeld() Held { return Held{held{Imp{}}} }

func Load() any { return []struct{ N int }{{1}} }

type A interface{ seal() string }

func One() any { return struct{ N int }{4} }
