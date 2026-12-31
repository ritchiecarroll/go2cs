// Package unnamed: a func type over a struct or an interface written in place.
package unnamed

import "fmt"

func call[F ~func(struct{ N int }) int](f F) int                             { return f(struct{ N int }{5}) }
func ret[F ~func() struct{ A, B string }](f F) string                        { return f().A + f().B }
func ifc[F ~func(interface{ M() int }) int](f F, m interface{ M() int }) int { return f(m) }
func mk[F ~func(struct{ N int }) int](k int) F {
	return func(s struct{ N int }) int { return s.N * k }
}

type Fn func(struct{ N int }) int
type T int

func (t T) M() int { return int(t) }

type H[F ~func(struct{ N int }) int] struct{ f F }

func (h H[F]) Do() int { return h.f(struct{ N int }{2}) }

// Run runs it.
func Run() {
	fmt.Println(call(func(s struct{ N int }) int { return s.N + 1 }), call(Fn(func(s struct{ N int }) int { return s.N })))
	fmt.Println(ret(func() struct{ A, B string } { return struct{ A, B string }{"a", "b"} }))
	fmt.Println(ifc(func(m interface{ M() int }) int { return m.M() * 2 }, T(4)))
	fmt.Println(mk[Fn](3)(struct{ N int }{4}), H[Fn]{mk[Fn](5)}.Do())
}
