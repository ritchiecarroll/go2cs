package lib

import "fmt"

type Agg interface{ Kind() string }
type Mark interface{ mark() }

type Num interface{ ~int64 | ~float64 }

type Hist[N Num] struct{ Count N }

func (h Hist[N]) Kind() string   { return fmt.Sprintf("hist %v", h.Count) }
func (h Hist[N]) String() string { return fmt.Sprintf("<%v>", h.Count) }
func (Hist[N]) mark()            {}

type Sum[N Num] struct {
	Points []Point[N]
	Mono   bool
}

func (s Sum[N]) Kind() string { return fmt.Sprint("sum ", len(s.Points), s.Mono, s.Points) }
func (Sum[N]) mark()          {}

type Point[N any] struct{ V N }

type Ptr[N any] struct{ V N }

func (p *Ptr[N]) Kind() string { return fmt.Sprint("ptr ", p.V) }

type Pair[K comparable, V any] struct {
	K K
	V V
}

func (p Pair[K, V]) Kind() string { return fmt.Sprint("pair ", p.K, p.V) }

type Typed[N any] interface{ Val() N }

func (p Point[N]) Val() N { return p.V }

type Metric struct {
	Name string
	Data Agg
	M    Mark
}

func IsHist(a any) (bool, bool) {
	_, i := a.(Hist[int64])
	_, f := a.(Hist[float64])
	return i, f
}
