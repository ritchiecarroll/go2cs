package util

type Kind int32

func (k Kind) Negate() Kind { return -k }
func (k Kind) Show() string { return "b.Kind" }

type Rec struct{ N int }

func (r Rec) Name() string { return "b.Rec" }
func (r *Rec) Bump()       { r.N += 10 }
