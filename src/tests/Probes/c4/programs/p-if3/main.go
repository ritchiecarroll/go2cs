package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

type F64 float64
type F32 float32
type C128 complex128
type SF struct {
	n int
	f F64
}
type Grid [2]int
type Grid2 [2]int
type Row []int
type Err1 string

func (e Err1) Error() string { return string(e) }

type ErrS struct{ msgs []string }

func (e ErrS) Error() string { return strings.Join(e.msgs, ",") }

type H func(string)
type Iface1 interface{ M() }
type Iface2 interface{ M() }
type X int

func (X) M() {}

func is[T any](v any) bool { _, ok := v.(T); return ok }
func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v [%T]\n", name, r, r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}
func local1() any { type L struct{ a int }; return L{1} }
func local2() any { type L struct{ a int }; return L{1} }
func varf(...int)  {}
func slf([]int)    {}
func varS(string, ...any) string { return "" }

func main() {
	var v any
	// variadic vs slice param
	v = varf
	_, a := v.(func(...int))
	_, b := v.(func([]int))
	v = slf
	_, c := v.(func(...int))
	_, d := v.(func([]int))
	fmt.Println("variadic:", a, b, c, d)
	switch any(varS).(type) {
	case func(string, []any) string:
		fmt.Println("slice form")
	case func(string, ...any) string:
		fmt.Println("variadic form")
	}
	fmt.Printf("%T %T %T\n", varf, slf, varS)
	// arrays in composites
	v = [][2]int{{1, 2}}
	_, a = v.([][3]int)
	_, b = v.([][2]int)
	fmt.Println("slice of arr:", a, b)
	v = map[string][2]int{"a": {1, 2}}
	_, a = v.(map[string][3]int)
	_, b = v.(map[string][2]int)
	fmt.Println("map of arr:", a, b)
	v = &[2]int{}
	_, a = v.(*[3]int)
	_, b = v.(*[2]int)
	fmt.Println("ptr arr:", a, b)
	v = (*[2]int)(nil)
	_, a = v.(*[3]int)
	_, b = v.(*[2]int)
	fmt.Println("nil ptr arr:", a, b)
	v = make(chan [2]int)
	_, a = v.(chan [3]int)
	_, b = v.(chan [2]int)
	fmt.Println("chan arr:", a, b)
	v = [2][3]int{}
	_, a = v.([2][4]int)
	_, b = v.([2][3]int)
	fmt.Println("arr arr:", a, b)
	v = [0]int{}
	_, a = v.([1]int)
	_, b = v.([0]int)
	fmt.Println("arr0:", a, b)
	v = func([2]int) {}
	_, a = v.(func([3]int))
	_, b = v.(func([2]int))
	fmt.Println("func arr:", a, b)
	v = [][2]int(nil)
	_, a = v.([][3]int)
	_, b = v.([][2]int)
	fmt.Println("nil slice arr:", a, b)
	v = [][2]int{}
	switch v.(type) {
	case [][3]int:
		fmt.Println("wrong [][3]")
	default:
		fmt.Println("right [][2]")
	}
	fmt.Println("eq arr0:", any([0]int{}) == any([1]int{}), any([2]string{}) == any([3]string{}), any([0]int{}) == any([0]string{}))
	am := map[any]int{[2]int{}: 1, [3]int{}: 2, [0]int{}: 3, Grid{}: 4, Grid2{}: 5}
	fmt.Println("map arr keys:", len(am), am[[2]int{}], am[[3]int{}], am[[0]int{}], am[Grid{}], am[Grid2{}], am[[4]int{}])
	// defined
	v = Grid{1, 2}
	_, a = v.([2]int)
	_, b = v.(Grid2)
	_, c = v.(Grid)
	fmt.Println("grid:", a, b, c, v == any(Grid2{1, 2}), v == any([2]int{1, 2}), v == any(Grid{1, 2}))
	v = Row{1}
	_, a = v.([]int)
	_, b = v.(Row)
	fmt.Println("row:", a, b)
	v = H(func(string) {})
	_, a = v.(func(string))
	_, b = v.(H)
	fmt.Println("H:", a, b)
	v = []X{1}
	fmt.Println("elem:", is[[]int](v), is[[]X](v), is[[]Iface1](v), is[[]any](v))
	v = []Iface1{X(1)}
	fmt.Println("iface elem:", is[[]Iface1](v), is[[]Iface2](v), is[[]any](v))
	v = map[string]Iface1{}
	fmt.Println("iface map:", is[map[string]Iface1](v), is[map[string]Iface2](v), is[map[string]any](v))
	v = new(Iface1)
	fmt.Println("iface ptr:", is[*Iface1](v), is[*Iface2](v), is[*any](v))
	v = func() Iface1 { return nil }
	fmt.Println("iface func:", is[func() Iface1](v), is[func() Iface2](v), is[func() any](v), is[func()](v))
	v = func() (int, error) { return 0, nil }
	fmt.Println("func2:", is[func() (int, error)](v), is[func() (int, any)](v), is[func() int](v))
	// struct tags & names
	v = struct {
		A int `json:"a"`
	}{1}
	fmt.Println("tags:", is[struct{ A int }](v), is[struct {
		A int `json:"a"`
	}](v), v == any(struct{ A int }{1}))
	v = struct{ A int }{1}
	fmt.Println("anon:", is[struct{ A int }](v), is[struct{ B int }](v), v == any(struct{ B int }{1}))
	fmt.Println("local:", local1() == local2(), local1() == local1())
	fmt.Printf("%T %T\n", local1(), local2())
	ch := make(chan int)
	v = (<-chan int)(ch)
	fmt.Println("chan dir:", is[chan int](v), is[<-chan int](v), is[chan<- int](v))
	fmt.Printf("%T\n", v)
	switch v.(type) {
	case chan int:
		fmt.Println("bidi")
	default:
		fmt.Println("recv")
	}
	v = []any{(<-chan int)(ch), ch}
	fmt.Printf("%T\n", v.([]any)[0])
	v = []<-chan int{ch}
	fmt.Printf("%T %v %v\n", v, is[[]chan int](v), is[[]<-chan int](v))
	// named float NaN
	nan := math.NaN()
	n := F64(nan)
	n32 := F32(nan)
	c1 := C128(complex(nan, 0))
	s1 := SF{1, n}
	ar := [2]F64{1, n}
	arf := [1]float64{nan}
	fmt.Println("nan cmp:", n == n, n32 == n32, c1 == c1, s1 == s1, ar == ar, arf == arf, any(n) == any(n), any(s1) == any(s1), any(ar) == any(ar), any(arf) == any(arf), n != n, s1 != s1, arf != arf, struct{ f float64 }{nan} == struct{ f float64 }{nan}, struct{ f [1]float32 }{} == struct{ f [1]float32 }{})
	m1 := map[F64]int{}
	m1[n]++
	m1[n]++
	m1[0]++
	m1[F64(math.Copysign(0, -1))]++
	m2 := map[SF]int{}
	m2[s1]++
	m2[s1]++
	m2[SF{0, 0}]++
	m2[SF{0, F64(math.Copysign(0, -1))}]++
	m3 := map[[2]F64]int{}
	m3[ar]++
	m3[ar]++
	m4 := map[any]int{}
	m4[n]++
	m4[n]++
	m4[s1]++
	m4[s1]++
	m4[arf]++
	m4[arf]++
	m5 := map[C128]int{}
	m5[c1]++
	m5[c1]++
	m6 := map[struct{ f float64 }]int{}
	m6[struct{ f float64 }{nan}]++
	m6[struct{ f float64 }{nan}]++
	m7 := map[F32]int{n32: 1}
	m7[n32]++
	fmt.Println("nan maps:", len(m1), m1[0], len(m2), m2[SF{}], len(m3), len(m4), len(m5), len(m6), len(m7), m1[n], m6[struct{ f float64 }{nan}])
	// error compare
	var e1, e2 error = Err1("a"), Err1("a")
	fmt.Println("err:", e1 == e2, errors.Is(e1, e2), e1 == Err1("a"), errors.Is(fmt.Errorf("%w", e1), Err1("a")))
	try("ErrS ==", func() any { var a, b error = ErrS{}, ErrS{}; return a == b })
	try("ErrS is", func() any { return errors.Is(ErrS{}, ErrS{}) })
	try("ErrS sw", func() any {
		var a error = ErrS{}
		switch a {
		case Err1("x"):
			return 1
		case error(ErrS{}):
			return 2
		}
		return 3
	})
	// iface field compare & array of iface
	type Box struct {
		v any
		n int
	}
	fmt.Println("box:", Box{1, 2} == Box{1, 2}, Box{int8(1), 2} == Box{1, 2}, Box{nil, 2} == Box{nil, 2}, [2]any{1, "a"} == [2]any{1, "a"}, [1]error{Err1("a")} == [1]error{Err1("a")})
	try("box uncmp", func() any { return Box{[]int{}, 1} == Box{[]int{}, 2} })
	try("box uncmp2", func() any { return Box{Row{}, 1} == Box{Row{}, 1} })
	try("box func", func() any { return Box{main, 1} == Box{main, 1} })
	try("any vs concrete uncmp", func() any { var a any = Row{}; return a == a })
	p1, p2 := new(struct{}), &struct{}{}
	_ = p2
	fmt.Println("ptr iface:", any(p1) == any(p1), any(&v) == any(&v))
	type Node struct {
		next *Node
		v    int
	}
	n1 := Node{nil, 1}
	n2 := n1
	n2.next, n1.next = &n1, &n1
	fmt.Println(n1 == n2)
	// blank fields ignored
	type Bk struct {
		a int
		_ int
		b string
	}
	fmt.Println(Bk{a: 1, b: "x"} == Bk{a: 1, b: "x"})
	// method through any-typed iface with embedded ptr nil
	type E struct{ *strings.Builder }
	try("nil embed", func() any { var s fmt.Stringer = E{}; return s.String() })
	try("assert to same named in msg", func() any { return local1().(fmt.Stringer) })
	try("assert ptr msg", func() any { var v any = &[]int{}; return v.(*[]string) })
	try("assert fn msg", func() any { return any(varS).(func(string, []any) string) })
	try("assert arr msg", func() any { return any([][2]int{}).([][3]int) })
	try("assert struct msg", func() any { return any(struct{ a int }{}).(struct{ b string }) })
	try("assert gen", func() any { return any(1).(map[string]map[int]*X) })
}
