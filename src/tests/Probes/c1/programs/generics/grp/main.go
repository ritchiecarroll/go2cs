package main

import (
	"fmt"
	"reflect"
)

type One[V any] struct{ v V }

func (o *One[V]) Ref(c <-chan V, a [2]V, f func([4]V)) [2]V { o.v = a[0]; return a }

type Plain struct{ v int }

func (p *Plain) Ref2(c <-chan int, a [2]int, f func([4]int)) [2]int { p.v = a[0]; return a }

type I interface {
	Ref2(c <-chan int, a [2]int, f func([4]int)) [2]int
}

func main() {
	fmt.Println(reflect.TypeOf(new(One[int])).Method(0).Type)
	fmt.Println(reflect.TypeOf(new(Plain)).Method(0).Type)
	fmt.Println(reflect.TypeOf((*Plain).Ref2))
	fmt.Println(reflect.TypeOf((*One[int]).Ref))
	fmt.Println(reflect.TypeFor[I]().Method(0).Type)
	fmt.Println(reflect.TypeOf(new(Plain).Ref2))
	fmt.Println(reflect.TypeOf(new(One[int]).Ref))
	fmt.Println(reflect.ValueOf(new(Plain)).Method(0).Type())
	fmt.Println(reflect.ValueOf(I(new(Plain))).Method(0).Type())
	var i I = new(Plain)
	fmt.Println(reflect.ValueOf(&i).Elem().Method(0).Type())
	m := reflect.ValueOf(new(Plain)).Method(0)
	fmt.Println(m.Type(), m.Type().In(1).Len(), m.Type().In(0).ChanDir(), reflect.TypeOf(m.Interface()))
}
