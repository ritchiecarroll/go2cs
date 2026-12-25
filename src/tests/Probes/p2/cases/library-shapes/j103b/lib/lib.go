package lib

type tok struct{ n int }

type Sealed interface {
	Name() string
	sealed(t tok, xs ...int) (int, *tok)
}

type Seal struct{ S string }

func (s Seal) Name() string { return s.S }
func (s Seal) sealed(t tok, xs ...int) (int, *tok) {
	return t.n + len(xs) + len(s.S), &tok{len(s.S)}
}

// SealBox and PtrBox are other packages' ways to the interface.
type SealBox struct{ Sealed }
type PtrBox struct{ *SealBox }
type inner struct{ Sealed }
type HidBox struct{ inner }

func NewHid(s Sealed) HidBox { return HidBox{inner{s}} }

type Gen[T any] interface {
	Get() T
	gen(T) string
}
type G struct{ V int }

func (g G) Get() int         { return g.V }
func (g G) gen(i int) string { return "gen" }

type Ext interface {
	Sealed
	Extra() string
}
type E struct{ Seal }

func (E) Extra() string { return "x" }

func Use(s Sealed) string {
	n, p := s.sealed(tok{100}, 1, 2)
	return s.Name() + string(rune('0'+n%10)) + string(rune('0'+p.n%10))
}

func Is(v any) string {
	if s, ok := v.(Sealed); ok {
		r := "sealed " + Use(s)
		if e, ok := v.(Ext); ok {
			r += " ext " + e.Extra()
		}
		return r
	}
	if g, ok := v.(Gen[int]); ok {
		return "gen " + g.gen(g.Get())
	}
	return "open"
}
