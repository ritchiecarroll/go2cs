package lib

type I interface{ before(n int) string }

// iface is unexported, and Use takes it.
type iface interface{ before(n int) string }

func Call(i I) string    { return i.before(1) }
func Use(i iface) string { return i.before(2) }

type Named struct{ N string }

func (n Named) before(int) string { return "named " + n.N }

type hidden struct{ N string }

func (h hidden) before(int) string { return "hidden " + h.N }

type counter struct{ C int }

func (c *counter) before(n int) string { c.C += n; return "count" + string(rune('0'+c.C)) }

func NewCounter() *counter { return &counter{C: 3} }

type Holds struct{ hidden }
type HoldsPtr struct{ *counter }
type HoldsVal struct{ counter }
type Deep struct{ Holds }
type DeepNamed struct{ Wrapped }
type Wrapped struct{ Named }
type Gen[T any] struct{ V T }

func (g Gen[T]) before(int) string { return "gen" }

type GenHolds[T any] struct{ Gen[T] }
type GenP[T any] struct{ V T }

func (g GenP[T]) before(int) string { return "genp" }

type List []string

func (l List) before(int) string { return "list " + l[0] }

type Fn func() string

func (f Fn) before(int) string { return "fn " + f() }

type Def Holds

func NewHolds(s string) Holds { return Holds{hidden{s}} }
func NewHoldsPtr() HoldsPtr   { return HoldsPtr{&counter{C: 5}} }

type Opts struct{ Name string }

type option interface{ apply(*Opts) }
type Option interface{ apply(*Opts) }

type OptFunc func(*Opts)

func (f OptFunc) apply(o *Opts) { f(o) }

type WithName struct{ N string }

func (w WithName) apply(o *Opts) { o.Name = w.N }

func New(opts ...option) string {
	var o Opts
	for _, opt := range opts {
		opt.apply(&o)
	}
	return o.Name
}

func NewE(opts ...Option) string {
	var o Opts
	for _, opt := range opts {
		opt.apply(&o)
	}
	return o.Name
}

type Valuer[T any] interface{ get(T) T }
type Cell[T any] struct{ V T }

func (c Cell[T]) get(T) T { return c.V }

func Get[T any](v Valuer[T]) T { var z T; return v.get(z) }
