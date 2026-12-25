package lib

type I interface{ Name() string }
type Two interface {
	Name() string
	Set(string)
}
type V struct{ N string }

func (v *V) Name() string { return v.N }
func (v *V) Set(s string) { v.N = s }
func New(s string) *V     { return &V{s} }

type Wrap struct{ I }

func NewWrap(s string) *Wrap { return &Wrap{New(s)} }

type Low struct{ Two }
type Deep struct{ Low }

func NewDeep(s string) *Deep { return &Deep{Low{New(s)}} }

func F[X I](x X) string { return x.Name() }

func Set[X Two](x X, s string) string { x.Set(s); return x.Name() }

type Holder[X I] struct{ V X }

func (h Holder[X]) Get() string { return h.V.Name() }
