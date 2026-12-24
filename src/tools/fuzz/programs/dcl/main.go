package main

import (
	"fmt"
	"reflect"
)

type F = func([2]int) <-chan int

func a(hs []F) map[string]F                               { return nil }
func b(p *F, c chan F, m map[string][]F) (r []F, e error) { return }
func v(n int, hs ...F)                                    {}
func w(hs ...[2]int) [][3]int                             { return nil }

type T struct{}

func (*T) A(hs []F, x [][2]int) *F { return nil }
func (T) V(xs ...[2]int)           {}

type I interface{ V(...[2]int) }

func main() {
	for _, f := range []any{a, b, v, w, (*T).A, (&T{}).A, T{}.V, T.V, I.V, I(T{}).V} {
		fmt.Println(reflect.TypeOf(f))
	}
	t := reflect.TypeOf(&T{})
	for i := range t.NumMethod() {
		fmt.Println(t.Method(i).Type, reflect.ValueOf(&T{}).Method(i).Type())
	}
	fmt.Println(reflect.TypeFor[I]().Method(0).Type, reflect.TypeOf(a).In(0).Elem() == reflect.TypeFor[F](), reflect.TypeOf(a).Out(0) == reflect.TypeFor[map[string]F]())
	fmt.Println(reflect.TypeOf(v).In(1).Elem() == reflect.TypeFor[F](), reflect.TypeOf(w).In(0) == reflect.TypeFor[[][2]int](), reflect.TypeOf(w).Out(0) == reflect.TypeOf([][3]int{}))
	fmt.Println(reflect.ValueOf(w).Call([]reflect.Value{reflect.Zero(reflect.TypeOf(w).In(0).Elem())})[0].Type())
}
