package lib2

type Decoder interface{ Decode() string }
type V struct{ s string }

func (V) Decode() string { return "V" }

type Inner struct{ V }
type Inner2 struct{ Inner }
type U struct{ s string }

func (U) Decode() string { return "U" }

type P struct{ s string }

func (p *P) Decode() string { return "P" + p.s }

type PInner struct{ P }
type u struct{ s string }

func (u) Decode() string { return "u" }

type Hidden struct{ u }
type B struct{ s string }

var last *string

func (b *B) Decode() string { last = &b.s; return "B" + *last }

type BInner struct{ B }
