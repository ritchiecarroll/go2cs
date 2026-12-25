package lib

type Base struct {
	id   int
	Name string
}

type Def Base

func NewDef() Def       { return Def{id: 2, Name: "def"} }
func NewBase() Base     { return Base{id: 4, Name: "base"} }
func ID(d Def) int      { return d.id }
func BaseID(b Base) int { return b.id }

type inner struct {
	Tag string
	n   int
}

type Pub struct {
	inner
	Extra int
}

type PubDef Pub

type PP struct{ *inner }

func NewPub(tag string) Pub { return Pub{inner{tag, 6}, 1} }
func NewPP(tag string) PP   { return PP{&inner{tag, 7}} }
func N(p Pub) int           { return p.n }
