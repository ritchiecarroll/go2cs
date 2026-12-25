// Defined channel types under reflect.Select and close, one adapter for an interface and its alias, lists of variadic
// funcs, func literals for a defined generic func type, and the address of an element of a type parameter's slice.
package main

import (
	"fmt"
	"reflect"
	"sync"

	"rr1/lib"
)

type Ch chan int
type RecvCh <-chan string
type SendCh chan<- int

type I interface{ M() string }
type A = I
type T struct{ N int }

func (t *T) M() string { return fmt.Sprint("T", t.N) }

type Fs []func(xs ...int) int
type Fm map[string]func(sep string, xs ...string) string
type Fa [2]func(...int) int
type Op[X any] func(a, b X) X
type Pred[X any] func(x X) bool
type Mk[X any] func() [2]X

func apply[X any](op Op[X], a, b X) X { return op(a, b) }
func keep[X any](p Pred[X], xs ...X) (out []X) {
	for _, x := range xs {
		if p(x) {
			out = append(out, x)
		}
	}
	return
}
func make2[X any](mk Mk[X]) [2]X { return mk() }

func addr[S ~[]E, E any](s S, i int) *E { return &s[i] }
func addrArr[E any](s [][2]E, i int) *E { return &s[i][1] }

type Ints []int

func sum(xs ...int) (n int) {
	for _, x := range xs {
		n += x
	}
	return
}

func main() {
	c := make(Ch, 1)
	r := make(chan string, 1)
	r <- "r"
	var rc RecvCh = r
	cases := []reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(rc)},
		{Dir: reflect.SelectSend, Chan: reflect.ValueOf(c), Send: reflect.ValueOf(7)},
	}
	i1, v1, ok1 := reflect.Select(cases[:1])
	i2, _, _ := reflect.Select(cases[1:])
	fmt.Println("01", i1, v1, ok1, i2, <-c, reflect.TypeOf(c), reflect.TypeOf(rc), reflect.TypeOf(c).ChanDir(), reflect.TypeOf(rc).ChanDir())
	cases = append(cases, reflect.SelectCase{Dir: reflect.SelectDefault})
	i3, _, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c)}, {Dir: reflect.SelectDefault}})
	var sc SendCh = (chan int)(c)
	i4, _, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: reflect.ValueOf(sc), Send: reflect.ValueOf(9)}})
	fmt.Println("02", i3, i4, <-c, len(cases))
	func() {
		d := make(Ch)
		defer close(d)
		var wg sync.WaitGroup
		e := make(Ch)
		wg.Add(1)
		go func() { defer wg.Done(); <-e }()
		go close(e)
		wg.Wait()
		_, open := <-e
		fmt.Println("03", open, cap(d))
	}()
	close(c)
	i5, v5, ok5 := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c)}})
	fmt.Println("04", i5, v5, ok5)

	t := &T{1}
	var i I = t
	var a A = t
	lt := &lib.T{N: 2}
	var li lib.I = lt
	var la lib.A = lt
	fmt.Println("05", i == a, i.M(), a.M(), li == la, lib.AsI(lt) == lib.AsA(lt), li == lib.AsA(lt), la.M(), fmt.Sprintf("%T %T", a, la))
	var x I = li
	var y lib.A = a
	fmt.Println("06", x.M(), y.M(), x == I(la), y == lib.I(i))

	fs := Fs{sum, func(xs ...int) int { return len(xs) }}
	fm := Fm{"join": func(sep string, xs ...string) string { return fmt.Sprint(sep, len(xs), xs) }}
	fa := Fa{sum, sum}
	ints := Ints{1, 2, 3}
	fmt.Println("07", fs[0](1, 2, 3), fs[1](), fs[0](ints...), fm["join"]("-", "a", "b"), fm["join"]("+"), fa[1](4, 5), len(fs))
	for _, f := range fs {
		fmt.Print("08 ", f(ints...), f(), " ")
	}
	fmt.Println()
	fmt.Println("09", apply(func(a, b int) int { return a + b }, 1, 2), apply(func(a, b string) string { return a + b }, "a", "b"),
		apply(func(a, b [2]int) [2]int { return [2]int{a[0] + b[0], a[1] * b[1]} }, [2]int{1, 2}, [2]int{3, 4}),
		keep(func(x int) bool { return x%2 == 1 }, 1, 2, 3), keep(func(s string) bool { return s != "" }, "", "k"),
		make2(func() [2]float64 { return [2]float64{1.5, 2.5} }))
	var op Op[float64] = func(a, b float64) float64 { return a / b }
	ops := map[string]Op[int]{"sub": func(a, b int) int { return a - b }}
	fmt.Println("10", op(1, 4), ops["sub"](5, 3), apply(ops["sub"], 9, 4), apply(Op[int](func(a, b int) int { return a * b }), 3, 4))

	p := addr(ints, 1)
	*p = 20
	strs := []string{"a", "b"}
	*addr(strs, 0) += "!"
	pairs := [][2]int{{1, 2}, {3, 4}}
	*addrArr(pairs, 1) = 40
	fmt.Println("11", ints, strs, pairs, *addr(Ints{7}, 0))
}
