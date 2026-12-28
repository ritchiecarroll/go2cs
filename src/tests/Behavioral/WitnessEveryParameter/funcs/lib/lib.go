package lib

type Handler interface {
	~func(string) string
	Name() string
}

type Mux[H Handler] struct{ hs []H }

func (m *Mux[H]) Add(h H) *Mux[H] { m.hs = append(m.hs, h); return m }
func (m *Mux[H]) Run(s string) (out string) {
	for _, h := range m.hs {
		out += h.Name() + ":" + h(s) + ";"
	}
	return
}
func NewMux[H Handler](hs ...H) *Mux[H] { return &Mux[H]{hs} }

type Up func(string) string

func (Up) Name() string { return "up" }

var Ups = NewMux[Up](func(s string) string { return s + "^" })

func Of(u Up) *Mux[Up] { return (&Mux[Up]{}).Add(u) }

type Doer interface{ Do() int }
type Pool[D Doer] struct{ d D }

func (p Pool[D]) Go() int     { return p.d.Do() }
func Put[D Doer](d D) Pool[D] { return Pool[D]{d} }
func Do[D Doer](ds []D) (n int) {
	for _, d := range ds {
		n += d.Do()
	}
	return
}

type Sealed interface{ do() int }

type SF func() int

func (f SF) do() int { return f() + 7 }

type Keep[S Sealed] struct{ S S }

func (k Keep[S]) Run() int       { return k.S.do() }
func RunIt[S Sealed](s ...S) int { return s[0].do() }

var _ = Keep[SF]{}
