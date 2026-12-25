package lib

type I interface{ before(n int) (string, error) }

type Named struct{ N string }

func (n Named) before(int) (string, error) { return "named " + n.N, nil }

type hidden struct{ N string }

func (h hidden) before(int) (string, error) { return "hidden " + h.N, nil }

type counter struct{ C int }

func (c *counter) before(n int) (string, error) { c.C += n; return "count", nil }

type Holds struct{ hidden }
type HoldsPtr struct{ *counter }
type HoldsVal struct{ counter }
type Deep struct{ Holds }
type HoldsI struct{ I }
type i2 interface{ before(n int) (string, error) }
type HoldsHiddenI struct{ i2 }
type Gen[T any] struct{ V T }

func (g Gen[T]) before(int) (string, error) { return "gen", nil }

type GenHolds[T any] struct{ Gen[T] }

type List []string

func (l List) before(int) (string, error) { return l[0], nil }

type Fn func() string

func (f Fn) before(int) (string, error) { return f(), nil }

type Def Holds
type DefNamed Named

func (d DefNamed) before(int) (string, error) { return "def " + d.N, nil }

func Call(i I) string { s, _ := i.before(1); return s }
