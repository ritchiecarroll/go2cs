// Package equal: a type made in generic code beside the one that the program writes.
package equal

import (
	"fmt"
	"reflect"
)

type Any interface{}
type Box[T any] struct{ V T }

func (b Box[T]) Type() reflect.Type            { return reflect.TypeFor[T]() }
func (b Box[T]) Is(t reflect.Type) bool        { return reflect.TypeFor[T]() == t }
func (b Box[T]) Of() reflect.Type              { return reflect.TypeOf(b.V) }
func f[T any]() reflect.Type                   { return reflect.TypeFor[T]() }
func of[T any](v T) reflect.Type               { return reflect.TypeOf(v) }
func via[T any]() reflect.Type                 { return f[T]() }
func sl[T any]() reflect.Type                  { return f[[]T]() }
func mapOf[K comparable, V any]() reflect.Type { return reflect.TypeFor[map[K]V]() }
func has[T any](x any) bool                    { _, ok := x.(T); return ok }
func viaHas[T any](x any) bool                 { return has[T](x) }
func (b Box[T]) Has(x any) bool                { _, ok := x.(T); return ok }

// Run runs it.
func Run() {
	t := reflect.TypeOf([]<-chan int{})
	a := reflect.TypeOf([]Any{})
	b := Box[[]<-chan int]{}
	c := Box[[]Any]{}
	fmt.Println("f", f[[]<-chan int]() == t, f[[]Any]() == a)
	fmt.Println("of", of([]<-chan int{}) == t, of([]Any{}) == a)
	fmt.Println("via", via[[]<-chan int]() == t, via[[]Any]() == a)
	fmt.Println("sl", sl[<-chan int]() == t, sl[Any]() == a)
	fmt.Println("Is", b.Is(t), c.Is(a))
	fmt.Println("Type", b.Type() == t, c.Type() == a)
	fmt.Println("Of", b.Of() == t, c.Of() == a, reflect.TypeOf(b.V) == t)
	fmt.Println("map", mapOf[string, <-chan int]() == reflect.TypeOf(map[string]<-chan int{}), mapOf[string, Any]() == reflect.TypeOf(map[string]Any{}))
	fmt.Println("mapT", mapOf[string, []Any]() == reflect.TypeOf(map[string][]Any{}))
	fv, gv := f[[]<-chan int], f[[]Any]
	fmt.Println("fv", fv() == t, gv() == a)
	tv, uv := reflect.TypeFor[string], reflect.TypeFor[[]Any]
	fmt.Println("tv", tv() == reflect.TypeOf(""), uv() == a)
	bv, cv := Box[[]<-chan int].Type, Box[[]Any].Type
	fmt.Println("bv", bv(b) == t, cv(c) == a)
	fmt.Println("has", has[[]<-chan int]([]<-chan int{}), viaHas[[]<-chan int]([]<-chan int{}), b.Has([]<-chan int{}))
	fmt.Println("hasA", has[[]Any]([]Any{}), viaHas[[]Any]([]Any{}), c.Has([]Any{}))
	m := map[reflect.Type]string{t: "recv", a: "any"}
	fmt.Println("m", m[via[[]<-chan int]()], m[b.Type()], m[c.Type()], m[reflect.TypeOf(b.V)])
	f1, f2 := reflect.TypeOf(b).Field(0).Type == t, reflect.TypeOf(c).Field(0).Type == a
	fmt.Println("field", f1, f2)
}
