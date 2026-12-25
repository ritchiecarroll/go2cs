package lib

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
