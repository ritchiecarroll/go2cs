package lib

type Pair interface {
	First() string
	Second() string
}

type Impl struct{ S string }

func (i Impl) First() string  { return i.S + ".First" }
func (i Impl) Second() string { return i.S + ".Second" }

type mid struct{ Pair }

// Box reaches Pair through a hidden struct, whose own field is exported.
type Box struct{ mid }

func NewBox(s string) Box { return Box{mid{Impl{s}}} }

type TApp struct{ Pair }
