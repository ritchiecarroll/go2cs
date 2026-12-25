package main

import (
	"fmt"
	"reflect"
)

type own struct{ I }

func (own) Dir(c chan int) chan string { return nil }

type two struct {
	T
	U
}
type U struct{}

func (U) Arr(a [4]int) [5]string { return [5]string{} }
func (U) Own(a [6]int)           {}

type deep struct{ mid }
type mid struct {
	U
	inner
}
type inner struct{ deeper }
type deeper struct{}

func (*deeper) Own(a [7]int) {}
func (*deeper) Low(a [8]int) {}

func ifaces() {
	var i I = T{}
	it := reflect.TypeOf(&i).Elem()
	v := reflect.ValueOf(&i).Elem()
	fmt.Println(it.Method(1).Type, v.Method(1).Type())
	fmt.Println(reflect.ValueOf(own{}).MethodByName("Dir").Type())
	fmt.Println(reflect.ValueOf(EI{T{}}).MethodByName("Dir").Type())
	fmt.Println(reflect.ValueOf(two{}).NumMethod())
	for _, x := range []any{two{}, &two{}, deep{}, &deep{}} {
		t := reflect.TypeOf(x)
		for i := range t.NumMethod() {
			fmt.Println(t.Method(i).Name, t.Method(i).Type, reflect.ValueOf(x).Method(i).Type())
		}
	}
}

func made() {
	f := reflect.MakeFunc(reflect.TypeOf(arr2), func(a []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.Zero(reflect.TypeOf([3]int{})), a[1]}
	})
	fmt.Println(f.Type())
	fmt.Printf("%T\n", f.Interface())
	g := f.Interface().(func([2]int, <-chan int) ([3]int, <-chan int))
	fmt.Printf("%T\n", g)
	_, bad := f.Interface().(func([4]int, <-chan int) ([3]int, <-chan int))
	fmt.Println(bad)
	var any1 any = reflect.TypeOf(T{}).Method(0).Func.Interface()
	fmt.Printf("%T\n", any1)
	type rec struct{ F any }
	r := rec{reflect.ValueOf(&T{}).MethodByName("Ptr").Interface()}
	fmt.Printf("%T\n", r.F)
}
func arr2(a [2]int, c <-chan int) ([3]int, <-chan int) { return [3]int{}, c }
