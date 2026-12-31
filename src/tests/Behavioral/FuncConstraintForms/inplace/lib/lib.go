// Package lib writes an unnamed struct in the constraint of its functions, and has no other name for it that a caller could use.
package lib

func Over[F ~func(struct{ N int }) int](f F) int { return f(struct{ N int }{7}) }

func Make[F ~func(struct{ N int }) int]() F {
	return func(s struct{ N int }) int { return s.N * 2 }
}

func Ret[F ~func() struct{ A, B string }](f F) string { r := f(); return r.A + r.B }

func Slices[F ~func([]struct{ N int }) int](f F) int { return f([]struct{ N int }{{1}, {2}}) }

func Iface[F ~func(interface{ M() int }) int](f F, v interface{ M() int }) int { return f(v) }

func Meth[F interface {
	~func(struct{ N int }) int
	Name() string
}](f F) string {
	return f.Name() + string(rune('0'+f(struct{ N int }{3})))
}
