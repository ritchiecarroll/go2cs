package main

import "fmt"

func double(x int) int { return 2 * x }

type named func(int) int
type C chan int
type C3 chan int
type D chan int

func dir[X ~chan int](c X) any { return (<-chan int)(any(c).(chan int)) }

type pair[K comparable, V any] struct{ K K; V V }

func ga[K comparable, V any](k K, v V) []pair[K, V] { return []pair[K, V]{{k, v}} }
func gb[V any, K comparable](k K, v V) []pair[K, V] { return []pair[K, V]{{k, v}} }

type A2 [2]int

func lit[A ~[2]T, T any](x, y T) A { var a A; a[0], a[1] = x, y; return a }

type Level int

func (l Level) String() string { return fmt.Sprint("L", int(l)) }
func show[T ~int](t T, str func(T) string) string { return str(t) }

type Mode string

func (m Mode) String() string { return "mode:" + string(m) }

type SS interface{ ~string; String() string }
type SI interface{ ~int; String() string }

func fs[T SS](t T) string { return t.String() + string(t) }
func fi[T SI](t T) string { return t.String() + fmt.Sprint(int(t)) }
func fin[T interface{ ~int; String() string }](ts []T) (s string) { for _, t := range ts { s += t.String() }; return }

type S2 = SS

func fa[T S2](t T) string { return t.String() }

type Pair [2]int

func (p Pair) Key() string { return fmt.Sprint(p[0]) }
func inner[K comparable, T ~[2]int](v T, key func(T) K) K { return key(v) }
func outer[K comparable, T ~[2]int](v T, key func(T) K) K { return inner(v, key) }

type into[K any] interface{ Into(K) K }
type Many []int

func (m Many) Into(k []int) []int { return append(k, m...) }
func nested[K any, T into[K]](v T, k K) K { return v.Into(k) }

type TSink[T any] interface{ Recv(T) }
type sinkImpl struct{ n int }

func (s *sinkImpl) Recv(v any) { s.n++ }
func tpRecv2[S TSink[any]](s S, item any) { s.Recv(item) }

type Sink interface{ Recv(any) }

func tpRecv[S Sink](s S) { s.Recv(1) }

type ConditionFunc func() (bool, error)

func poll(f func() (bool, error)) { fmt.Println(f()) }
func poll2(f ConditionFunc)       { fmt.Println(f()) }

type point struct{ X, Y int }
type celsius point

func scale[T ~struct{ X, Y int }](v T, get func(T) point, mk func(point) T) T { p := get(v); p.X *= 2; return mk(p) }
func zeroT[T ~struct{ X, Y int }]() T { return T{} }
func dbl(p point) point { p.X *= 2; return p }

func isNilP[T ~*int](p T) bool  { return p == nil }
func isNilS[T ~[]int](p T) bool { return p == nil }

type Cplx interface{ ~complex64 | ~complex128 }

func cx[T Cplx](v T) (T, bool) { var o T = 1; switch v { case 1: return v*2 + o, v == 1 }; return 3, false }
func not[T ~bool](a T, neg func(T) T) T { return neg(a) }

type T struct{ n int }

func ok(f func() int, m int) bool { return f() < m }

func chf[C ~chan E, E any](c C, e E) (E, bool) { c <- e; v := <-c; return v, c == nil }

func main() {
	f := (func(int) int)(double)
	fmt.Println(f(8), named(double)(7))
	c3 := make(C3, 2)
	c3 <- 4
	fmt.Println(len(c3), cap(c3))
	c := make(C, 2)
	d := D((chan int)(c))
	d <- 1
	fmt.Println(len(c), <-c)
	fmt.Printf("%T\n", dir(make(chan int)))
	func() { defer func() { fmt.Println("defined", recover() != nil) }(); dir(make(C)) }()
	fmt.Println(ga("a", 1), gb("b", 2))
	fmt.Println(lit[[2]int](1, 2), lit[A2](3, 4))
	fmt.Println(show(Level(3), Level.String), fs(Mode("x")), fi(Level(4)), fin([]Level{1, 2}), fa(Mode("q")))
	fmt.Println(outer(Pair{5, 6}, Pair.Key), nested(Many{2}, []int{1}))
	si := &sinkImpl{}
	tpRecv(si)
	var ts TSink[any] = si
	tpRecv2(ts, 2)
	fmt.Println(si.n)
	poll(func() (bool, error) { return true, nil })
	poll2(func() (bool, error) { return true, nil })
	poll(ConditionFunc(func() (bool, error) { return false, nil }))
	fmt.Println(scale(celsius{1, 2}, func(c celsius) point { return point(c) }, func(p point) celsius { return celsius(p) }), zeroT[celsius](), celsius(dbl(point(celsius{4, 5}))))
	fmt.Println(isNilP(new(int)), isNilS([]int(nil)))
	fmt.Println(cx(complex(1, 0)))
	fmt.Println(not(true, func(b bool) bool { return !b }))
	for t := (T{0}); ; t.n += 10 {
		if !ok(func() int { return t.n }, 30) {
			break
		}
		fmt.Println(t.n)
	}
	for t := 0; ok(func() int { return t }, 30); t += 10 {
		fmt.Println(t)
	}
	fmt.Println(chf(make(C, 1), 3))
}
