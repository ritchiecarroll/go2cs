package lib2

type P struct{ N int }

func (P) First() string { return "first" }

func (p *P) Second() string { p.N++; return "second" }

type alias = P

type plain struct{ P }

type gen[T any] struct{ val T }

func (g gen[T]) First() string { return "gen first" }

func (g *gen[T]) Second() string { return "gen second" }

type G[T any] struct {
	alias
	val T
}

type H[T any] struct {
	P
	val T
}

type K[T any] struct {
	plain
	val T
}

type own[T any] struct {
	N   int
	val T
}

func (o own[T]) First() string { return "own first" }

func (o *own[T]) Second() string { return "own second" }

type holds struct{ own[int] }

type holdsH struct{ H[int] }

type Exp struct{ own[string] }

type X1 struct{ G[int] }

type X2 struct{ H[int] }

type X3 struct{ K[int] }

type X4 struct{ *G[int] }

type X5 struct{ holds }

type X6 struct{ *gen[int] }

type X7 struct{ gen[int] }

type X8 struct{ holdsH }

type X9 struct{ Exp }

type X10 struct{ plain }

type X11 struct{ alias }

type X12 struct{ *plain }

type X13 struct{ X1 }

type X14 struct {
	G[string]
	extra int
}
