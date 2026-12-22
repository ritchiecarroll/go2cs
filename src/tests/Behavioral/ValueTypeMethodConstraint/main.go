// Program ValueTypeMethodConstraint gives a type parameter with a method constraint a type C# cannot make implement the
// interface: a func type, which is a C# delegate, and a struct or number of another package (time.Duration under
// fmt.Stringer). Go checks the method set alone.
package main

import (
	"fmt"
	"net/netip"
	"sort"
	"time"
)

type Equaler[T any] interface{ Equal(T) bool }

type HandlerFunc func(int) int

func (h HandlerFunc) Serve(v int) int { return h(v) }

type Server interface{ Serve(int) int }

type own int

func (o own) String() string   { return fmt.Sprint("own", int(o)) }
func (o own) Equal(p own) bool { return o%10 == p%10 }

type ptr struct{ n int }

func (p *ptr) String() string { return fmt.Sprint("ptr", p.n) }

func index[T Equaler[T]](xs []T, x T) int {
	for i, y := range xs {
		if y.Equal(x) {
			return i
		}
	}
	return -1
}

type namer interface{ String() string }

func show[S namer](s S) string { return s.String() }

func inline[S interface{ String() string }](s S) string { return "<" + s.String() + ">" }

func inlineSelf[T interface{ Equal(T) bool }](a, b T) bool { return a.Equal(b) }

func pairOf[K comparable, S fmt.Stringer](k K, s S) map[K]S {
	_ = s.String()
	return map[K]S{k: s}
}

func outer[S fmt.Stringer](s S) string { return inner(s) + inner2(&s) }

func inner[S fmt.Stringer](s S) string { return "inner " + s.String() }

func inner2[S fmt.Stringer](s *S) string { return " inner2 " + (*s).String() }

func toIface[S fmt.Stringer](s S) (fmt.Stringer, any) { return s, s }

func zero[S fmt.Stringer]() string {
	var s S
	return s.String()
}

func byName[S fmt.Stringer](xs ...S) []S {
	sort.Slice(xs, func(i, j int) bool { return xs[i].String() < xs[j].String() })
	return xs
}

func kind[S fmt.Stringer](s S) string {
	_ = s.String()
	switch v := any(s).(type) {
	case time.Duration:
		return fmt.Sprint("duration ", int64(v))
	case own:
		return "own"
	case *ptr:
		return "ptr"
	}
	return fmt.Sprintf("%T", s)
}

type table[S Server] struct {
	name string
	s    S
}

func (t *table[S]) call(v int) int { return t.s.Serve(v) }

func newTable[S Server](name string, s S) *table[S] { return &table[S]{name, s} }

type set[S fmt.Stringer] map[string]S

func (m set[S]) add(s S) { m[s.String()] = s }

type twice[S Server] struct{ table[S] }

func same[S Server](s S) S { return s }

func total[S Server](v int, ss ...S) (sum int) {
	for _, s := range ss {
		sum += s.Serve(v)
	}
	return
}

// Pipe is a generic func type, and does a generic interface.
type Pipe[T any] func(T) T

func (p Pipe[T]) Do(v T) T { return p(p(v)) }

type does[T any] interface{ Do(T) T }

func throughConstraint[P does[T], T any](p P, v T) T { return p.Do(v) }

func throughInterface[T any](p does[T], v T) T { return p.Do(v) }

func apply(f func(time.Duration) string, d time.Duration) string { return f(d) }

func main() {
	t0 := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	fmt.Println(index([]time.Time{t0.Add(1), t0}, t0), index([]own{1, 2, 3}, 12))
	fmt.Println(inline(time.Second), inline(own(3)), inline(&ptr{4}))
	fmt.Println(inlineSelf(t0, t0.In(time.UTC)), inlineSelf(own(1), own(12)))
	fmt.Println(pairOf("a", time.Minute), pairOf(1, own(5)))
	fmt.Println(outer(time.Hour), outer(own(6)), outer(&ptr{7}))
	i, a := toIface(time.Millisecond)
	fmt.Println(i, a, i == fmt.Stringer(time.Millisecond), a.(time.Duration) == time.Millisecond)
	fmt.Printf("%T %T\n", i, a)
	fmt.Println(zero[time.Duration](), zero[own](), zero[netip.Addr]())
	ds := []time.Weekday{time.Wednesday, time.Monday, time.Friday}
	fmt.Println(byName(ds...), ds, byName(time.March, time.April))
	fmt.Println(kind(time.Second), kind(own(1)), kind(&ptr{1}), kind(time.Monday))
	t := newTable("t", HandlerFunc(func(v int) int { return v * 2 }))
	fmt.Println(t.name, t.call(21))
	fmt.Printf("%T\n", t)
	s := set[time.Month]{}
	s.add(time.May)
	fmt.Println(s, len(s))
	w := twice[HandlerFunc]{table[HandlerFunc]{"w", func(v int) int { return v - 1 }}}
	fmt.Println(w.call(5))
	fmt.Println(apply(inline[time.Duration], 5), apply(outer, 6))

	h := HandlerFunc(func(v int) int { return v + 1 })
	fmt.Println(same(h)(2), total(3, h, h), total[HandlerFunc](1))
	inc := Pipe[int](func(n int) int { return n + 1 })
	fmt.Println(throughInterface[int](inc, 6), throughConstraint(inc, 5))
	fmt.Println(show(netip.IPv4Unspecified()), show(time.Monday))
}
