// Package lib has the shapes of the main package for another package to use and to embed.
package lib

type Namer interface{ Who() string }

type Both interface {
	Who() string
	Tag() string
}

type Num struct{ S string }

func (n Num) Who() string { return "Num " + n.S }

func (n Num) Tag() string { return "Tag " + n.S }

// Sealed has a method that no other package can name.
type Sealed interface{ who() string }

type Impl struct{ S string }

func (i Impl) who() string { return "Impl " + i.S }

func Call(s Sealed) string { return s.who() }

type Q struct{ Who string }

// Value and Pointer have an ordinary field named as its struct type, with a field named as the promoted method.
type Value struct {
	Namer
	Q Q
}

type Pointer struct {
	Namer
	Q *Q
}
