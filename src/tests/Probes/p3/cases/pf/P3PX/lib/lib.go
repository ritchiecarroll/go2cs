package lib

type Inner struct{ Kind string }

type Base struct {
	Inner
	Seq int
}

func (b Base) Kind() string { return "lib.Base.Kind:" + b.Inner.Kind }

// Over has Base's fields and not its method: Kind is the field.
type Over Base

type E struct{}

func (E) Tag() string { return "E.Tag" }

type Deeper struct{ Tag string }
type Inner2 struct{ Deeper }

// Holder's Tag is E's method, one embed down; the field is two down.
type Holder struct {
	E
	Inner2
}

// Over2 keeps the promoted method.
type Over2 Holder

func NewBase(k string) Base     { return Base{Inner{k}, 1} }
func NewHolder(t string) Holder { return Holder{E{}, Inner2{Deeper{t}}} }
