// Package typefor names each shape of a type argument, in reflect.TypeFor, in a generic function and in a generic type.
package typefor

import (
	"fmt"
	"reflect"
	. "reflect"
)

type Any interface{}
type DS []<-chan int
type DM map[string]chan<- int
type DA [2]<-chan int
type DF func(<-chan int) chan<- int
type DP *[]<-chan int
type DAny []Any
type Box[T any] struct{ V T }
type Pair[K comparable, V any] struct {
	K K
	V V
}
type LS[T any] []T

func f[T any]() reflect.Type      { return reflect.TypeFor[T]() }
func g[T any](v T) string         { return fmt.Sprint(reflect.TypeFor[T](), reflect.TypeFor[[]T]()) }
func zero[T any]() (t T)          { return }
func id[T any](v T) T             { return v }
func size[S ~[]E, E any](s S) int { return len(s) }

type fields struct {
	A Box[[]<-chan int]
	B Box[[]Any]
	C *Box[map[string]chan<- int]
	D Pair[string, []<-chan int]
}

// Run prints them.
func Run() {
	t := reflect.TypeOf([]<-chan int{})
	fmt.Println(t == reflect.TypeFor[[]<-chan int]())
	tr := reflect.TypeFor[[]<-chan int]()
	fmt.Println(tr, TypeFor[[]chan<- int](), reflect.TypeFor[[]chan int]())
	fmt.Println(reflect.TypeFor[<-chan int](), reflect.TypeFor[chan<- (<-chan int)](), reflect.TypeFor[chan []<-chan int]())
	fmt.Println(reflect.TypeFor[map[string]<-chan int](), reflect.TypeFor[map[<-chan int][]chan<- int](), reflect.TypeFor[map[string]map[string]<-chan string]())
	fmt.Println(reflect.TypeFor[[2]<-chan int](), reflect.TypeFor[[2][3]chan<- int](), reflect.TypeFor[[2][]<-chan int](), reflect.TypeFor[[][2]<-chan int]())
	fmt.Println(reflect.TypeFor[[][]<-chan int](), reflect.TypeFor[[][][]Any](), reflect.TypeFor[[]map[string][]<-chan int]())
	fmt.Println(reflect.TypeFor[*<-chan int](), reflect.TypeFor[*[]<-chan int](), reflect.TypeFor[**[]Any](), reflect.TypeFor[*[2]<-chan int]())
	fmt.Println(reflect.TypeFor[func(<-chan int)](), reflect.TypeFor[func() []<-chan int](), reflect.TypeFor[func(...<-chan int) (chan<- int, error)](), reflect.TypeFor[func([]Any, ...Any) map[string]Any](), reflect.TypeFor[func(func(<-chan int)) func() []Any]())
	fmt.Println(reflect.TypeFor[[]Any](), reflect.TypeFor[map[string]Any](), reflect.TypeFor[[2]Any](), reflect.TypeFor[*Any](), reflect.TypeFor[chan Any](), reflect.TypeFor[Any]())
	fmt.Println(reflect.TypeFor[DS](), reflect.TypeFor[DM](), reflect.TypeFor[DA](), reflect.TypeFor[DF](), reflect.TypeFor[DP](), reflect.TypeFor[DAny](), reflect.TypeFor[[]DS](), reflect.TypeFor[map[string]DF](), reflect.TypeFor[*DA]())
	fmt.Println(reflect.TypeFor[DS]().Elem(), reflect.TypeFor[DM]().Elem(), reflect.TypeFor[DA]().Elem(), reflect.TypeFor[DF]().In(0), reflect.TypeFor[DP]().Elem(), reflect.TypeFor[DAny]().Elem())
	fmt.Println(f[[]<-chan int](), f[map[string]chan<- int](), f[[][]<-chan int](), f[*[]<-chan int](), f[func(<-chan int) []Any](), f[[]Any](), f[DS](), f[<-chan int](), f[[]DS]())
	fmt.Println(g([]<-chan int{}), g([]Any{}), g(map[string]chan<- int{}))
	b := Box[[]<-chan int]{}
	fmt.Println(b.V == nil, len(b.V), Box[[]Any]{[]Any{1}}.V, Pair[string, []<-chan int]{"k", nil}.K)
	p := &Box[map[string]chan<- int]{map[string]chan<- int{}}
	p.V["a"] = nil
	fmt.Println(len(p.V), len(zero[[]<-chan int]()), len(id([]<-chan int{nil})), len(id[[]Any](nil)), size([]<-chan int{nil}), size[[]Any]([]Any{1, 2}), size[DS](DS{nil}))
	fmt.Println(len(LS[<-chan int]{nil}), len(LS[[]<-chan int]{nil, nil}), len(LS[Any]{1}))
	var fs fields
	fmt.Println(fs.A.V == nil, fs.B.V == nil, fs.C == nil, fs.D.V == nil)
	_, ok := any(b).(Box[[]<-chan int])
	fmt.Println(ok, reflect.TypeFor[Box[[]<-chan int]]().Kind(), reflect.TypeFor[error](), reflect.TypeFor[struct{ C []<-chan int }]())
	type local []<-chan int
	fmt.Println(reflect.TypeFor[local](), reflect.TypeFor[[]local](), reflect.TypeFor[local]().Elem())
	ts := []reflect.Type{reflect.TypeFor[[]<-chan int](), 1: reflect.TypeFor[map[string][]Any]()}
	fmt.Println(ts, map[reflect.Type]int{reflect.TypeFor[[]<-chan int](): 1}[t])
	fn := reflect.TypeFor[[]<-chan int]
	fmt.Println(fn() == t)
	switch t {
	case reflect.TypeFor[[]chan int]():
		fmt.Println("both")
	case reflect.TypeFor[[]<-chan int]():
		fmt.Println("recv")
	}
	fmt.Println("same", f[[]<-chan int]() == t, f[[]Any]() == reflect.TypeOf([]Any{}), f[[]chan int]() == t, f[[]any]() == reflect.TypeOf([]Any{}))
	for _, o := range []func() reflect.Type{f[[]<-chan int], reflect.TypeFor[[]<-chan int], f[[]Any], reflect.TypeFor[[]Any], reflect.TypeFor[[]chan int]} {
		fmt.Println(o() == t, o() == reflect.TypeOf([]Any{}), o())
	}
	c, d := reflect.TypeFor[<-chan int], f[<-chan int]
	fmt.Println(c() == reflect.TypeOf((<-chan int)(nil)), d() == reflect.TypeOf((<-chan int)(nil)))
	defer fmt.Println(reflect.TypeFor[[]<-chan int]())
	defer reflect.TypeFor[[]<-chan int]()
}
