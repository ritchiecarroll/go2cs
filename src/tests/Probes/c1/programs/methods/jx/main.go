package main

import (
	"fmt"
	"reflect"

	"jx/lib"
)

type T struct{ A [2]int }

func (T) Arr(a [2]int) [3]string          { return [3]string{} }
func (T) Dir(a <-chan int) chan<- string  { return nil }
func (T) Fn(f func([2]int) int) *[5]uint8 { return nil }
func (*T) Ptr(a *[2]int) <-chan int       { return nil }

type I interface {
	Arr(a [2]int) [3]string
	Dir(a <-chan int) chan<- string
}
type G[V any] struct{ v V }

func (G[V]) Get(a [2]V) [3]V { return [3]V{} }

type E struct{ T }
type EP struct{ *T }
type EL struct{ lib.T }
type EI struct{ I }
type N func([2]int)

func (N) Ch(c chan<- [2]int, f func(<-chan int)) (<-chan int, [2][3]int, error) {
	return nil, [2][3]int{}, nil
}

func show(v any) {
	r := reflect.ValueOf(v)
	t := r.Type()
	for i := 0; i < t.NumMethod(); i++ {
		m := r.Method(i).Type()
		fmt.Println(t, t.Method(i).Name, "|", m, "|", t.Method(i).Type, "|", r.MethodByName(t.Method(i).Name).Type())
		for j := 0; j < m.NumIn(); j++ {
			in := m.In(j)
			fmt.Print("  in ", in, " ", in.Kind())
			if in.Kind() == reflect.Array {
				fmt.Print(" ", in.Len())
			}
			if in.Kind() == reflect.Chan {
				fmt.Print(" ", in.ChanDir())
			}
			fmt.Println()
		}
		for j := 0; j < m.NumOut(); j++ {
			fmt.Println("  out", m.Out(j))
		}
	}
}

func main() {
	ifaces()
	made()
	show(T{})
	show(&T{})
	show(E{})
	show(G[int]{})
	show(EP{&T{}})
	show(EL{})
	show(&EL{})
	show(N(nil))
	show(lib.T{})
	show(&lib.T{})
	it := reflect.TypeFor[I]()
	for i := 0; i < it.NumMethod(); i++ {
		fmt.Println(it.Method(i).Name, it.Method(i).Type)
	}
	var i I = T{}
	fmt.Println(reflect.ValueOf(&i).Elem().Method(0).Type(), reflect.ValueOf(&i).Elem().Method(1).Type())
	fmt.Println(reflect.ValueOf(T{}).Method(0).Type() == reflect.TypeOf(T{}.Arr), reflect.ValueOf(T{}).Method(1).Type() == reflect.TypeOf(func(<-chan int) chan<- string { return nil }))
	fn := reflect.ValueOf(T{}).Method(1).Interface()
	_, okd := fn.(func(<-chan int) chan<- string)
	_, okb := fn.(func(chan int) chan string)
	_, oka := reflect.ValueOf(T{}).Method(0).Interface().(func([2]int) [3]string)
	_, okc := reflect.ValueOf(T{}).Method(0).Interface().(func([4]int) [3]string)
	fmt.Println(okd, okb, oka, okc)
	fmt.Printf("%T\n", reflect.ValueOf(T{}).Method(0).Interface())
	out := reflect.ValueOf(T{}).Method(0).Call([]reflect.Value{reflect.ValueOf([2]int{1, 2})})
	fmt.Println(out[0].Type(), out[0].Len())
}
