// Package shape: class-B probes. Every generic below spells the pointer-method idiom inline and is
// instantiated only by importers.
package shape

func Lit[S any, P interface {
	*S
	Name() string
}](s S) string {
	f := func() string { return P(&s).Name() }
	return "lit " + f()
}

func Erased[S any, P interface {
	*S
	Name() string
}](s S) int {
	var p P = &s
	_ = p
	return 1
}

// Namer is the same idiom as a named generic constraint.
type Namer[S any] interface {
	*S
	Name() string
}

func innerNamed[S any, P Namer[S]](s S) string { return "innerNamed " + P(&s).Name() }

// FwdNamed forwards its own P to another generic under the same named constraint.
func FwdNamed[S any, P Namer[S]](s S) string { return innerNamed[S, P](s) }

func Pair[A any, PA interface {
	*A
	Name() string
}, B any, PB interface {
	*B
	Name() string
}](a A, b B) string {
	return PA(&a).Name() + "+" + PB(&b).Name()
}

func Set[S any, P interface {
	*S
	SetName(string)
	Name() string
}](s S, n string) string {
	p := P(&s)
	p.SetName(n)
	return "set " + p.Name()
}

func ViaPtr[S any, P interface {
	*S
	Name() string
}](p P) string {
	return "viaptr " + p.Name()
}

func Names[S any, P interface {
	*S
	Name() string
}](ps []P) string {
	out := "names"
	for _, p := range ps {
		out += " " + p.Name()
	}
	return out
}

func Loop[S any, P interface {
	*S
	SetName(string)
	Name() string
}](ss []S) string {
	out := "loop"
	for i := range ss {
		p := P(&ss[i])
		p.SetName(p.Name() + "!")
		out += " " + p.Name()
	}
	return out
}

// Own is an element declared in the home package.
type Own struct{ N string }

func (o *Own) Name() string     { return "own:" + o.N }
func (o *Own) SetName(s string) { o.N = s }

// Home instantiates one of them in the home package itself.
func Home() string { return Lit(Own{N: "h"}) }
