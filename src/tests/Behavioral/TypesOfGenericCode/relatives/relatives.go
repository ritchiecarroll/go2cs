// Package relatives: the same for each kind of type, in maps and struct keys.
package relatives

import (
	"fmt"
	"reflect"
	"sync"
)

type Any interface{}
type Rd interface{ Read() }
type Box[T any] struct{ V T }

func of[T any](v T) reflect.Type { return reflect.TypeOf(v) }
func f[T any]() reflect.Type     { return reflect.TypeFor[T]() }
func via[T any]() reflect.Type   { return f[T]() }
func toAny[T any](v T) any       { return v }

type key struct {
	t reflect.Type
	n int
}

func same[T any](n string, v T) {
	w := reflect.TypeOf(v)
	_ = w
	fmt.Println(n, of(v) == via[T]())
}

// Run runs it.
func Run() {
	var r <-chan int = make(chan int)
	var s chan<- int = make(chan int)
	fmt.Println("chan", of(r) == reflect.TypeOf(r))
	fmt.Println("func", of(func(<-chan int) {}) == reflect.TypeOf(func(<-chan int) {}), via[func(<-chan int)]() == reflect.TypeOf(func(<-chan int) {}), of[func(<-chan int)](nil) == reflect.TypeOf(func(<-chan int) {}))
	fmt.Println("funcs", of([]func(<-chan int){}) == reflect.TypeOf([]func(<-chan int){}), via[func([]Any) []Any]() == reflect.TypeFor[func([]Any) []Any]())
	fmt.Println("ptr", of(&r) == reflect.TypeOf(&r), of(&[]Any{}) == reflect.TypeOf(&[]Any{}))
	fmt.Println("arr", of([2]Any{}) == reflect.TypeOf([2]Any{}), of([2]<-chan int{}) == reflect.TypeOf([2]<-chan int{}), of([3]Any{}) == reflect.TypeOf([2]Any{}))
	fmt.Println("map", of(map[string][]Any{}) == reflect.TypeOf(map[string][]Any{}), of(map[<-chan int]Any{}) == reflect.TypeOf(map[<-chan int]Any{}))
	fmt.Println("cc", of(make(chan []Any)) == reflect.TypeOf(make(chan []Any)), of(make(chan (<-chan int))) == reflect.TypeOf(make(chan (<-chan int))))
	fmt.Println("box", of(Box[[]Any]{}) == reflect.TypeOf(Box[[]Any]{}), of(Box[<-chan int]{}) == reflect.TypeOf(Box[<-chan int]{}), via[Box[[]Any]]() == reflect.TypeFor[Box[[]Any]]())
	fmt.Println("rd", of([]Rd{}) == reflect.TypeOf([]Rd{}), of([]error{}) == reflect.TypeOf([]error{}))
	fmt.Println("any", reflect.TypeOf(toAny([]Any{})) == reflect.TypeOf([]Any{}), reflect.TypeOf(toAny([]chan<- int{s})) == reflect.TypeOf([]chan<- int{}))
	fmt.Println("elem", via[[]Any]().Elem() == reflect.TypeFor[[]Any]().Elem(), of([][]Any{}).Elem() == reflect.TypeOf([]Any{}))
	fmt.Println("sliceof", reflect.SliceOf(of([]Any{})) == reflect.TypeOf([][]Any{}), reflect.PointerTo(of([]Any{})) == reflect.TypeOf(&[]Any{}))
	t, g := reflect.TypeOf([]Any{}), of([]Any{})
	fmt.Println("key", key{t, 1} == key{g, 1}, any(t) == any(g), [1]reflect.Type{t} == [1]reflect.Type{g})
	m := map[reflect.Type]int{t: 1}
	mk := map[key]int{{t, 1}: 2}
	ma := map[any]int{t: 3}
	fmt.Println("maps", m[g], mk[key{g, 1}], ma[g])
	m2 := map[reflect.Type]int{g: 1}
	m2[t] += 5
	fmt.Println("add", m2[g], m2[t], len(m2))
	delete(m2, t)
	delete(m2, g)
	fmt.Println("del", len(m2))
	var sm sync.Map
	sm.Store(t, "x")
	v, ok := sm.Load(g)
	fmt.Println("sync", v, ok)
	_, loaded := sm.LoadOrStore(g, "y")
	fmt.Println("los", loaded)
	switch g {
	case t:
		fmt.Println("switch t")
	default:
		fmt.Println("default")
	}
	fmt.Println("assign", g.AssignableTo(t), t.AssignableTo(g), g.ConvertibleTo(t))
	x := reflect.New(t).Elem()
	x.Set(reflect.ValueOf(toAny([]Any{1})))
	fmt.Println("set", x.Len(), reflect.DeepEqual(toAny([]Any{1}), []Any{1}))
}
