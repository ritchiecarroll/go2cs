// Package x declares the generics. It imports nothing of y or z, so it can name neither's types.
package x

// named is gentype's namedObject: unexported, comparable beside a method.
type named interface {
	comparable
	GetName() *string
}

// Applier is gentype's ClientWithApply: a generic named type whose method compares against the zero C and calls C's
// method.
type Applier[C named] struct{ last C }

func (a *Applier[C]) Apply(c C) string {
	a.last = c
	if c == *new(C) {
		return "<nil>"
	}
	return *c.GetName()
}

// Same is Go's pointer equality on C: the same pointer, not an equal pointee.
func (a *Applier[C]) Same(c C) bool { return a.last == c }

// Object is tools/cache's Object: exported.
type Object interface {
	GetName() *string
}

// Store is a generic named type whose methods call T's: it carries a witness in its identity.
type Store[T Object] struct{ items []T }

func (s *Store[T]) Add(t T) { s.items = append(s.items, t) }

func (s *Store[T]) Names() []string {
	var out []string
	for _, t := range s.items {
		out = append(out, *t.GetName())
	}
	return out
}

// local keeps Store and Applier witnessed in x (tools/cache's own pointer instantiations), so y's use is an instantiation of
// another package's witness declaration (the informers' class).
type local struct{ n string }

func (l *local) GetName() *string { return &l.n }

// L is an exported element x instantiates Store with itself, so its pair is placed in x (section 9's I-assembly arm).
type L struct{ N string }

func (l *L) GetName() *string { return &l.N }

func Local() []string {
	var ls Store[*L]
	ls.Add(&L{N: "L"})
	_ = ls.Names()
	var s Store[*local]
	var ap Applier[*local]
	l := &local{n: "l"}
	s.Add(l)
	if !ap.Same(l) && ap.Apply(l) == "l" && ap.Same(l) {
		return s.Names()
	}
	return nil
}
