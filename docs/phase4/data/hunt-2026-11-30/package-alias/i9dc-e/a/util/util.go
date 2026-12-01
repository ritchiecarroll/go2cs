package util

type Kind uint64

func (k Kind) Twice() Kind  { return k * 2 }
func (k Kind) Show() string { return "a.Kind" }

type Rec struct{ N int }

func (r Rec) Name() string { return "a.Rec" }
func (r *Rec) Bump()       { r.N++ }
