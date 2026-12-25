// Package lib holds generic functions over a type parameter constrained to a func type.
package lib

import "fmt"

type Unary interface{ ~func(int) int }

func Apply[F ~func(int) int](f F, x int) int { return f(x) }
func ApplyNamed[F Unary](f F, x int) int     { return f(x) + 1 }
func IsNil[F ~func(int) int](f F) bool       { return f == nil }
func Keep[F ~func(int) int](f F) F           { return f }
func ToPlain[F ~func(int) int](f F) func(int) int {
	return f
}
func FromPlain[F ~func(int) int](g func(int) int) F { return F(g) }
func Zero[F ~func(int) int]() F {
	var z F
	return z
}
func TypeName[F ~func(int) int](f F) string { return fmt.Sprintf("%T", f) }
func AsAny[F ~func(int) int](f F) any       { return f }

func Compose[F ~func(int) int](f, g F) F {
	return func(x int) int { return g(f(x)) }
}

func Outer[F ~func(int) int](f F, x int) int {
	return Apply(f, x) + Apply(Keep(f), x) + Apply[func(int) int](f, x) + ApplyNamed(f, x)
}

func CallVar[F ~func(...int) int](f F) int { return f(1, 2, 3)*100 + f()*10 + f([]int{4, 5}...) }

func Call2[F ~func(string) (int, error)](f F, s string) (int, error) { return f(s) }

func Call2Named[F ~func(string) (int, error)](f F, s string) string {
	n, err := f(s)
	return fmt.Sprint(n, err)
}

func Collect[F ~func(yield func(int) bool)](seq F) []int {
	var r []int
	for v := range seq {
		r = append(r, v)
	}
	return r
}

func FirstTwo[F ~func(yield func(int, string) bool)](seq F) string {
	r := ""
	n := 0
	for k, v := range seq {
		r += fmt.Sprint(k, v, ";")
		n++
		if n == 2 {
			break
		}
	}
	return r
}

func Count[F ~func(yield func() bool)](seq F) int {
	n := 0
	for range seq {
		n++
	}
	return n
}

type Holder[F ~func(int) int] struct {
	F F
	M map[string]F
	S []F
}

func (h *Holder[F]) Run(x int) int {
	r := h.F(x)
	r += h.M["k"](x)
	for _, f := range h.S {
		r += f(x)
	}
	return r
}

func (h *Holder[F]) Set(f F) {
	h.F = f
	h.M = map[string]F{"k": f}
	h.S = append(h.S, f, f)
}

func NewHolder[F ~func(int) int](f F) *Holder[F] {
	return &Holder[F]{F: f, M: map[string]F{"k": f}, S: []F{f}}
}

func Through[F ~func(int) int](f F, x int) int {
	ch := make(chan F, 1)
	ch <- f
	g := <-ch
	return g(x)
}
