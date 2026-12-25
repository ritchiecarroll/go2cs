package lib

type hidden struct {
	secret int
	Open   string
}

type Base2 struct {
	hidden
	Name string
}

type Def2 Base2

func NewDef2() Def2 { return Def2{hidden{5, "open"}, "def2"} }

func Secret(d Def2) int { return d.secret }

// A struct, not a defined type, with the same private name below an unexported embed.
type Plain struct {
	hidden
	Name string
}

func NewPlain() Plain { return Plain{hidden{6, "plain"}, "pl"} }

func PlainSecret(p *Plain) int { return p.secret }

type GBase[T any] struct {
	hidden
	V T
}

type GDef[T any] GBase[T]

func NewGDef[T any](v T) GDef[T] { return GDef[T]{hidden{7, "g"}, v} }

func GSecret[T any](d GDef[T]) int { return d.secret }
