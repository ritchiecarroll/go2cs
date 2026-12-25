package record

type base struct{ N int }

type A = base

func New(n int) A { return A{n} }
