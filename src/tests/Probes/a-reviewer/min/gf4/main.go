// Harder identity cases for a type declared in a generic function: the type as a type argument and inside composite
// types, the same name in two functions, a package-level type of the same name, type arguments of every kind, chains
// of local types, reflect over composites.
package main

import (
	"errors"
	"fmt"
	"reflect"
)

type item struct{ pkg int }
type Named int
type MyInt = int
type Box[T any] struct{ v T }
type shape interface{ Area() float64 }
type sq struct{ s float64 }

func (q sq) Area() float64 { return q.s * q.s }

func num[T any](n int) any {
	type num int
	return num(n)
}

func f[T any]() any {
	type item struct{ n int }
	return item{1}
}

func g[T any]() any {
	type item struct{ n int }
	return item{1}
}

func wrap[U any](u U) any {
	type w struct{ u U }
	return w{u}
}

func composites[T comparable](v T) []any {
	type loc struct{ v T }
	type tag int
	l := loc{v}
	return []any{
		[]loc{l}, map[tag]loc{1: l}, &l, [2]tag{1, 2}, make(chan loc, 1), func(loc) tag { return 0 },
		Box[loc]{l}, Box[tag]{2}, wrap(l), wrap(tag(3)), struct{ l loc }{l}, map[loc][]*tag{},
	}
}

func chain[T any]() []any {
	type a int
	type b a
	type c []b
	type al = a
	type d struct {
		a
		b b
		c c
	}
	var x al = 3
	return []any{a(1), b(1), c{1}, x, d{1, 2, c{3}}, a(1) == a(x-2)}
}

func viaIface[T any](s float64) (shape, bool, bool) {
	type holder struct {
		shape
		v T
	}
	type empty struct{}
	h := &holder{shape: sq{s}}
	var sh shape = h
	_, back := sh.(*holder)
	_, notValue := sh.(holder)
	_ = empty{}
	return sh, back, notValue
}

func empties[T any]() any {
	type empty struct{}
	return empty{}
}

func later[T any](v T) func() any {
	type kept struct{ v T }
	k := kept{v}
	return func() any { return k }
}

func deferred[T any]() (out any) {
	type failure struct{ msg string }
	defer func() {
		if r := recover(); r != nil {
			_, mine := r.(failure)
			out = fmt.Sprintf("%T %v %v", r, r, mine)
		}
	}()
	panic(failure{"boom"})
}

func asError[T any]() error {
	type sentinel struct{ error }
	return sentinel{errors.New("s")}
}

func main() {
	fmt.Printf("01 %T %T %T %T\n", f[int](), g[int](), item{}, num[int](1))
	fmt.Println("02", f[int]() == g[int](), f[int]() == f[int](), f[int]() == any(item{1}), g[string]() == g[int]())
	fmt.Printf("03 %T %T %T %T %T\n", num[MyInt](1), num[Named](1), num[any](1), num[error](1), num[fmt.Stringer](1))
	fmt.Println("04", num[MyInt](1) == num[int](1), num[Named](1) == num[int](1), num[any](1) == num[interface{}](1), num[error](1) == num[any](1))
	fmt.Printf("05 %T %T %T %T %T\n", num[*int](1), num[func(int) string](1), num[chan<- bool](1), num[[3]int](1), num[Box[int]](1))
	fmt.Printf("06 %T %T %T %T\n", num[map[string]Box[[]int]](1), num[struct{}](1), num[item](1), num[*Box[Named]](1))
	fmt.Println("07", num[*int](1) == num[*int](1), num[[3]int](1) == num[[4]int](1), num[Box[int]](1) == num[Box[int]](1), num[Box[int]](1) == num[Box[int8]](1))

	for i, v := range composites(1) {
		fmt.Printf("08.%02d %T\n", i, v)
	}
	ci, cs := composites(1), composites("s")
	same, differ := 0, 0
	for i := range ci {
		if reflect.TypeOf(ci[i]) == reflect.TypeOf(composites(2)[i]) {
			same++
		}
		if reflect.TypeOf(ci[i]) != reflect.TypeOf(cs[i]) {
			differ++
		}
	}
	fmt.Println("09 composites", same, differ, len(ci))
	t0 := reflect.TypeOf(ci[0])
	t2 := reflect.TypeOf(ci[2])
	fmt.Println("10 reflect", t0.String(), t0.Elem().Name(), t0.Elem().Kind(), t2.Kind(), t2.Elem().NumField(), t2.Elem() == t0.Elem(), reflect.TypeOf(ci[1]).Key().Name(), reflect.DeepEqual(ci[0], composites(1)[0]), reflect.DeepEqual(ci[10], cs[10]))

	for i, v := range chain[int]() {
		fmt.Printf("11.%d %T %v\n", i, v, v)
	}
	fmt.Println("12 chain", chain[int]()[0] == chain[int]()[0], chain[int]()[0] == chain[string]()[0], chain[int]()[0] == chain[int]()[1], chain[int]()[0] == chain[int]()[3])

	s1, back, notValue := viaIface[int](3)
	s2, _, _ := viaIface[string](3)
	fmt.Printf("13 %T %T %v %v %v %v\n", s1, s2, s1.Area(), back, notValue, reflect.TypeOf(s1) == reflect.TypeOf(s2))
	fmt.Printf("14 %T %T %v %v\n", empties[int](), empties[string](), empties[int]() == empties[int](), empties[int]() == empties[string]())
	k1, k2 := later(1), later("s")
	fmt.Printf("15 %T %T %v %v\n", k1(), k2(), k1() == later(1)(), k1() == any(1))
	fmt.Println("16", deferred[int](), deferred[[]string]())
	e1, e2 := asError[int](), asError[string]()
	fmt.Printf("17 %T %T %v %v %v\n", e1, e2, e1, e1 == e2, errors.Is(e1, e1))
	m := map[any]string{}
	for _, v := range []any{f[int](), g[int](), f[string](), item{1}, num[int](1), num[Named](1), num[MyInt](1), empties[int](), empties[bool](), struct{}{}} {
		m[v] = fmt.Sprintf("%T", v)
	}
	fmt.Println("18 map", len(m), m[f[int]()], m[g[int]()], m[item{1}], m[num[int](1)], m[empties[bool]()])
}
