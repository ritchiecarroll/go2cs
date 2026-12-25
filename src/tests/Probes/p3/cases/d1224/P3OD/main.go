// A type parameter inside the struct behind the pointer.
package main

import "fmt"

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func g1[T any](v T) any    { return &struct{ X T }{v} }
func g2[T any](a any) bool { _, ok := a.(*struct{ X T }); return ok }
func g3[T any](v T) (T, bool) {
	var a any = &struct{ X T }{v}
	p, ok := a.(*struct{ X T })
	return p.X, ok
}

type pair[K comparable, V any] struct{ m map[K]V }

func (p pair[K, V]) mk(k K, v V) any {
	return &struct {
		K K
		V V
	}{k, v}
}
func (p pair[K, V]) ask(a any) bool {
	_, ok := a.(*struct {
		K K
		V V
	})
	return ok
}

func main() {
	line(1, g2[int](g1(1)), g2[string](g1(1)), g2[int](&struct{ X int }{1}), g2[string](g1("s")))
	v, ok := g3("x")
	n, ok2 := g3(4)
	line(2, v, ok, n, ok2)
	p := pair[string, int]{}
	q := pair[int, string]{}
	line(3, p.ask(p.mk("a", 1)), q.ask(p.mk("a", 1)), q.ask(q.mk(1, "a")))
}
