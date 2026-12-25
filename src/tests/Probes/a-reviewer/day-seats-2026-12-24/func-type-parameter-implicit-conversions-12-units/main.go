// A type parameter constrained to a func type: the conversions Go makes without writing them, and the iterator shapes.
package main

import (
	"fmt"
	"iter"
	"reflect"
	"runtime"
	"slices"
	"strings"
)

type Op func(int) int

func (o Op) Name() string { return "op" }

type Either interface{ Op | func(int) int }

func double(x int) int { return 2 * x }
func inc(x int) int    { return x + 1 }

func whoami(x int) int {
	pc, _, _, _ := runtime.Caller(0)
	name := runtime.FuncForPC(pc).Name()
	return x + len(name[strings.LastIndex(name, ".")+1:])
}

func gather[F ~func(int) int](f F, g func(int) int) (out []func(int) int, fs []F) {
	out = append(out, f)
	out = append(out, g, f)
	fs = append(fs, g)
	fs = append(fs, f, g)
	return
}

func many[F ~func(int) int](x int, fs ...F) int {
	for _, f := range fs {
		x = f(x)
	}
	return x
}

func plainMany(x int, fs ...func(int) int) int {
	for _, f := range fs {
		x = f(x)
	}
	return x
}

func relay[F ~func(int) int](f F, x int) int {
	return plainMany(x, f, f) + many(x, f) + many[func(int) int](x, f, f) + plainMany(x, []func(int) int{f}...)
}

func named[F ~func(int) int](f F) (g func(int) int, h F) {
	g = f
	h = g
	var k F = g
	var p func(int) int = k
	g = p
	return
}

func cross[F, G ~func(int) int](f F) G { return G(f) }

func either[F Either](f F, x int) int { return f(x) }

func curry[F ~func(int) func() int](f F, x int) int { return f(x)() }

func sel[F ~func(int) int](f F, x int) int {
	ch := make(chan func(int) int, 1)
	select {
	case ch <- f:
	default:
	}
	var g F = <-ch
	return g(x)
}

func back[F ~func(int) int](f F) (F, bool, bool) {
	a, ok := any(f).(F)
	_, plain := any(f).(func(int) int)
	return a, ok, plain
}

func mapAll[T any, F ~func(T) T](xs []T, f F) []T {
	out := make([]T, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func take[T any, I ~func(func(T) bool)](seq I, n int) I {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		i := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			i++
			if i == n {
				return
			}
		}
	}
}

func filter[T any, I ~func(func(T) bool)](seq I, keep func(T) bool) I {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func toSlice[T any, I ~func(func(T) bool)](seq I) []T {
	var out []T
	seq(func(v T) bool {
		out = append(out, v)
		return true
	})
	return out
}

func pairs[K comparable, V any, I ~func(func(K, V) bool)](seq I) string {
	r := ""
	for k, v := range seq {
		r += fmt.Sprint(k, "=", v, ";")
	}
	return r
}

type Seq[T any] func(yield func(T) bool)

func (s Seq[T]) Len() int {
	n := 0
	for range s {
		n++
	}
	return n
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func u0001() string {
	out, fs := gather(Op(double), inc)
	r := ""
	for _, f := range out {
		r += fmt.Sprint(f(5), " ")
	}
	for _, f := range fs {
		r += fmt.Sprint(f(5), f.Name(), " ")
	}
	return r + fmt.Sprintf("%T %T %d %d", out[0], fs[0], len(out), len(fs))
}

func u0002() string {
	return fmt.Sprint(many(1, double, inc), many(1, Op(double), Op(inc)), many[Op](1), relay(double, 1), relay(Op(inc), 1))
}

func u0003() string {
	g, h := named(Op(double))
	g2, h2 := named(inc)
	var nilOp Op
	g3, h3 := named(nilOp)
	return fmt.Sprint(g(2), h(2), h.Name(), g2(2), h2(2), g3 == nil, h3 == nil, fmt.Sprintf("%T %T %T", g, h, h2))
}

func u0004() string {
	a := cross[Op, func(int) int](double)
	b := cross[func(int) int, Op](double)
	c := cross[Op, Op](double)
	var n func(int) int
	d := cross[func(int) int, Op](n)
	return fmt.Sprint(a(1), b(1), b.Name(), c(1), d == nil, fmt.Sprintf("%T %T %T", a, b, c), either(double, 4), either(Op(inc), 4))
}

func u0005() string {
	add := func(x int) func() int { return func() int { return x + 1 } }
	return fmt.Sprint(curry(add, 4), sel(double, 4), sel(Op(inc), 4))
}

func u0006() string {
	a, ok, plain := back(Op(double))
	b, ok2, plain2 := back(inc)
	return fmt.Sprint(a(3), ok, plain, b(3), ok2, plain2, a.Name())
}

func u0007() string {
	up := func(s string) string { return strings.ToUpper(s) }
	type Str func(string) string
	return fmt.Sprint(mapAll([]int{1, 2, 3}, double), mapAll([]int{1, 2}, Op(inc)), mapAll([]string{"a", "b"}, up), mapAll([]string{"c"}, Str(up)), mapAll[float64]([]float64{1.5}, func(f float64) float64 { return f * 2 }))
}

func u0008() string {
	values := slices.Values([]int{1, 2, 3, 4, 5, 6})
	even := func(x int) bool { return x%2 == 0 }
	t := take(values, 4)
	f := filter(take(values, 5), even)
	own := Seq[string](func(yield func(string) bool) {
		for _, s := range []string{"x", "y", "z"} {
			if !yield(s) {
				return
			}
		}
	})
	two := take(own, 2)
	return fmt.Sprint(toSlice(t), toSlice(f), toSlice(take(values, 0)), toSlice(two), two.Len(), own.Len(), fmt.Sprintf("%T|%T", t, two), slices.Collect(iter.Seq[int](take(values, 2))))
}

func u0009() string {
	m := slices.All([]string{"a", "b"})
	return pairs(m) + pairs(iter.Seq2[int, string](m)) + pairs(func(yield func(string, bool) bool) { _ = yield("k", true) && yield("l", false) })
}

func u0010() string {
	keep := func(f Op) Op { return f }
	return fmt.Sprint(reflect.ValueOf(mapKeep(double)).Pointer() == reflect.ValueOf(double).Pointer(), reflect.ValueOf(mapKeep(Op(double))).Pointer() == reflect.ValueOf(double).Pointer(), reflect.ValueOf(keep(double)).Kind(), reflect.TypeOf(mapKeep(Op(double))).Name())
}

func mapKeep[F ~func(int) int](f F) F {
	var g func(int) int = f
	return F(g)
}

func u0011() string {
	return fmt.Sprint(whoami(0), many(0, whoami), relay(whoami, 0), mapKeep(Op(whoami))(0), cross[func(int) int, Op](whoami)(0))
}

func u0012() string {
	name := func(f any) string {
		full := runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()
		return full[strings.LastIndex(full, ".")+1:]
	}
	return fmt.Sprint(name(double), name(mapKeep(double)), name(mapKeep(Op(inc))), name(cross[Op, func(int) int](double)))
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
}
