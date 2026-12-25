// Defined func types over arrays: what %T and reflect say of the type and of its values, where the value is a plain
// function, an instance of a generic one, a method value, a closure or a conversion.
package main

import (
	"fmt"
	"reflect"
)

type N func(a [3]int, b [2]int)
type Res func() [4]int
type Both func(a [3]int) ([2]string, [5]byte)
type Deep func(a [2][3]string, f func([4]int) [1]int) map[[2]int][3]string
type Var func(xs ...[2]int) [2]int
type Ptr func(p *[3]int, s [][2]int, c chan [4]int) *[5]int
type GenF[T any] func(a T, b [2]int) T
type Hold struct {
	F N
	R Res
	B Both
}

type T struct{}

func plainN(a [3]int, b [2]int)                                 {}
func genN[X any](a X, b [2]int)                                 {}
func genBoth[X, Y any](a X) (Y, [5]byte)                        { var y Y; return y, [5]byte{} }
func genRes[X any]() X                                          { var x X; return x }
func genDeep[X any](a [2]X, f func([4]int) [1]int) map[[2]int]X { return nil }
func (T) N(a [3]int, b [2]int)                                  {}
func (T) Res() [4]int                                           { return [4]int{1, 2, 3, 4} }
func variadic(xs ...[2]int) [2]int                              { return xs[0] }
func ptr(p *[3]int, s [][2]int, c chan [4]int) *[5]int          { return nil }

func desc(tag string, v any) {
	t := reflect.TypeOf(v)
	fmt.Printf("%s %T | %v | in", tag, v, t)
	for i := 0; i < t.NumIn(); i++ {
		fmt.Printf(" %v", t.In(i))
	}
	fmt.Print(" | out")
	for i := 0; i < t.NumOut(); i++ {
		fmt.Printf(" %v", t.Out(i))
	}
	fmt.Printf(" | variadic %v name %q\n", t.IsVariadic(), t.Name())
}

func try(tag string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(tag, "panic")
		}
	}()
	fmt.Println(tag, f())
}

func main() {
	desc("01", N(plainN))
	desc("02", N(genN[[3]int]))
	desc("03", N(T{}.N))
	desc("04", N(func(a [3]int, b [2]int) {}))
	desc("05", plainN)
	desc("06", genN[[3]int])
	desc("07", genN[[7]int])
	desc("08", T{}.N)
	desc("09", Res(genRes[[4]int]))
	desc("10", Res(T{}.Res))
	desc("11", genRes[[4]int])
	desc("12", Both(genBoth[[3]int, [2]string]))
	desc("13", genBoth[[3]int, [2]string])
	desc("14", Deep(genDeep[[3]string]))
	desc("15", genDeep[[3]string])
	desc("16", Var(variadic))
	desc("17", variadic)
	desc("18", Ptr(ptr))
	desc("19", GenF[[3]int](func(a [3]int, b [2]int) [3]int { return a }))
	desc("20", GenF[int](func(a int, b [2]int) int { return a }))
	h := Hold{plainN, genRes[[4]int], genBoth[[3]int, [2]string]}
	desc("21", h.F)
	desc("22", h.R)
	desc("23", h.B)
	ht := reflect.TypeFor[Hold]()
	fmt.Println("24", ht.Field(0).Type, ht.Field(1).Type, ht.Field(2).Type)
	fmt.Println("25", reflect.TypeFor[N]() == reflect.TypeOf(N(plainN)), reflect.TypeFor[N]() == reflect.TypeOf(N(genN[[3]int])),
		reflect.TypeOf(N(plainN)) == reflect.TypeOf(N(genN[[3]int])), reflect.TypeOf(h.F) == reflect.TypeFor[N](),
		reflect.TypeOf(plainN) == reflect.TypeOf(genN[[3]int]), reflect.TypeOf(plainN) == reflect.TypeOf(genN[[7]int]))
	fmt.Println("26", reflect.TypeFor[Res]() == reflect.TypeOf(h.R), reflect.TypeFor[Both]() == reflect.TypeOf(h.B),
		reflect.TypeFor[Deep]() == reflect.TypeOf(Deep(genDeep[[3]string])), reflect.TypeFor[Res]() == reflect.TypeOf(Res(T{}.Res)))
	fmt.Println("27", reflect.TypeFor[N](), reflect.TypeFor[Res](), reflect.TypeFor[Both](), reflect.TypeFor[Deep](), reflect.TypeFor[Var](),
		reflect.TypeFor[Ptr](), reflect.TypeFor[GenF[[3]int]](), reflect.TypeFor[GenF[[1][2]int]]())
	var vals = []any{N(plainN), N(genN[[3]int]), Res(genRes[[4]int]), plainN, genN[[3]int], genN[[7]int], func(a [3]int, b [2]int) {}}
	m := map[reflect.Type]string{}
	for _, v := range vals {
		m[reflect.TypeOf(v)] += "x"
	}
	fmt.Println("29", len(m), m[reflect.TypeFor[N]()], m[reflect.TypeFor[func([3]int, [2]int)]()], m[reflect.TypeFor[func([7]int, [2]int)]()])
	rv := reflect.ValueOf(Res(T{}.Res))
	try("30a", func() any { out := rv.Call(nil); return fmt.Sprint(out[0].Type(), out[0].Len(), out[0].Interface()) })
	try("30b", func() any { return rv.Type().AssignableTo(reflect.TypeFor[func() [4]int]()) })
	try("30c", func() any { return rv.Type().ConvertibleTo(reflect.TypeFor[func() [5]int]()) })
	try("30d", func() any { return reflect.TypeFor[N]().ConvertibleTo(reflect.TypeFor[func([3]int, [2]int)]()) })
	try("30e", func() any { return reflect.TypeFor[N]().ConvertibleTo(reflect.TypeFor[func([3]int, [3]int)]()) })
	try("30f", func() any { return reflect.TypeFor[N]().AssignableTo(reflect.TypeFor[func([3]int, [2]int)]()) })
	try("30g", func() any { return reflect.TypeOf(plainN).AssignableTo(reflect.TypeFor[N]()) })
	try("30h", func() any { return reflect.TypeOf(plainN).AssignableTo(reflect.TypeFor[func([3]int, [3]int)]()) })
	mk := reflect.MakeFunc(reflect.TypeFor[Both](), func(args []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf([2]string{"a", fmt.Sprint(args[0].Len())}), reflect.ValueOf([5]byte{1})}
	})
	s, bts := mk.Interface().(Both)([3]int{})
	fmt.Println("31", mk.Type(), s, bts)
}
