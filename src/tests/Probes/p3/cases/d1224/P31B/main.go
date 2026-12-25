// Generic func types with methods, given to interfaces.
package main

import "fmt"

type Module interface{ Close() error }
type Caller interface{ Call(n int) string }
type Named interface{ Name() string }

type bound[T Module] func(T, int) string

func (f bound[T]) Call(n int) string {
	var z T
	return f(z, n)
}
func (f bound[T]) Name() string { return fmt.Sprintf("bound[%T]", *new(T)) }

type less[T ~int | ~string] func(a, b T) bool

func (f less[T]) Call(n int) string {
	var z T
	return fmt.Sprint(f(z, z), n)
}

type plain[T any] func(T) string

func (f plain[T]) Call(n int) string {
	var z T
	return f(z) + fmt.Sprint(n)
}

type keyed[K comparable] func(K) int

func (f keyed[K]) Call(n int) string {
	var z K
	return fmt.Sprint(f(z) + n)
}

type door int

func (d door) Close() error { return nil }

type file struct{ name string }

func (f *file) Close() error { return nil }

func wrap[T Module](f bound[T]) []Caller {
	return []Caller{f, bound[T](func(t T, n int) string { return "w" + fmt.Sprint(n) })}
}

type holder[T Module] struct{ f bound[T] }

func (h holder[T]) caller() Caller { return h.f }
func (h *holder[T]) named() Named  { return h.f }

func viaAny[T Module](f bound[T]) (string, bool) {
	var a any = f
	c, ok := a.(Caller)
	if !ok {
		return "", false
	}
	return c.Call(1), true
}

func main() {
	d := bound[door](func(d door, n int) string { return fmt.Sprint("d", int(d)+n) })
	p := bound[*file](func(f *file, n int) string { return fmt.Sprint("p", f == nil, n) })
	i := bound[Module](func(m Module, n int) string { return fmt.Sprint("i", m == nil, n) })
	cs := []Caller{d, p, i}
	for k, c := range cs {
		fmt.Println(1, k, c.Call(k), c.(Named).Name())
	}

	var c1 Caller = less[int](func(a, b int) bool { return a <= b })
	var c2 Caller = less[string](func(a, b string) bool { return a < b })
	var c3 Caller = plain[float64](func(f float64) string { return fmt.Sprint(f) })
	var c4 Caller = keyed[string](func(s string) int { return len(s) })
	fmt.Println(2, c1.Call(1), c2.Call(2), c3.Call(3), c4.Call(4))

	ws := wrap(d)
	h := holder[door]{d}
	fmt.Println(3, ws[0].Call(1), ws[1].Call(2), h.caller().Call(3), h.named().Name())

	s, ok := viaAny(p)
	var a any = d
	_, isCaller := a.(Caller)
	_, isBound := cs[0].(bound[door])
	_, isOther := cs[0].(bound[*file])
	kind := "?"
	switch cs[1].(type) {
	case bound[door]:
		kind = "door"
	case bound[*file]:
		kind = "file"
	}
	fmt.Println(4, s, ok, isCaller, isBound, isOther, kind, fmt.Sprintf("%T", cs[2]))
}
