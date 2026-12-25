package main

import (
	"fmt"
	"reflect"
)

type S struct{ F func([7]byte) }

func (S) M([2]int) (r [3]int) { return }
func f1([][2]int)             {}
func f2(map[[2]int]bool)      {}
func f3(...[2]int)            {}

type P[T any] struct{ V T }

func tr(n string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "panic", e)
		}
	}()
	fmt.Println(n, f())
}

func main() {
	var g func([8]byte)
	s := S{}
	fmt.Println(reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&g).Elem(), reflect.TypeOf(s.M), reflect.ValueOf(s).Method(0).Type(), reflect.TypeOf(g))
	fmt.Println(reflect.TypeOf(f1), reflect.TypeOf(f2), reflect.TypeOf(f3), reflect.TypeOf(P[func([2]int)]{}).Field(0).Type)
	c := make(chan int, 2)
	mk := func(t any) func() any {
		return func() any {
			return reflect.MakeFunc(reflect.TypeOf(t), func([]reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf((<-chan int)(c))} }).Call(nil)[0].Type()
		}
	}
	tr("mk literal recv", mk(func() <-chan int { return nil }))
	tr("mk nil recv", mk((func() <-chan int)(nil)))
	tr("mk literal send", mk(func() chan<- int { return nil }))
	tr("mk literal both", mk(func() chan int { return nil }))
	call := func(f any, a any) func() any {
		return func() any { return reflect.ValueOf(f).Call([]reflect.Value{reflect.ValueOf(a)})[0] }
	}
	tr("call literal recv<-send", call(func(c <-chan int) int { return cap(c) }, (chan<- int)(c)))
	tr("call literal recv<-recv", call(func(c <-chan int) int { return cap(c) }, (<-chan int)(c)))
	tr("call literal both<-send", call(func(c chan int) int { return cap(c) }, (chan<- int)(c)))
	tr("call literal variadic", call(func(c ...<-chan int) int { return cap(c[0]) }, (chan<- int)(c)))
}
