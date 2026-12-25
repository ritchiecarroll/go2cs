package main

import (
	"fmt"
	"reflect"
)

func f() <-chan int { return nil }

type I interface{ Get() <-chan int }
type T struct{}

func (T) Get() <-chan int { return nil }

func main() {
	s := make([]<-chan int, 2)
	x := reflect.ValueOf(s).Index(0).Interface()
	_, ok := x.(<-chan int)
	fmt.Println("assert recv", ok)
	_, ok = x.(chan int)
	fmt.Println("assert two-way", ok)
	switch x.(type) {
	case <-chan int:
		fmt.Println("switch recv")
	default:
		fmt.Println("switch other")
	}
	m := map[string]<-chan int{"a": nil}
	y := reflect.ValueOf(m).MapIndex(reflect.ValueOf("a")).Interface()
	_, ok = y.(<-chan int)
	fmt.Println("assert map", ok)
	r := reflect.ValueOf(f).Call(nil)[0]
	_, ok = r.Interface().(<-chan int)
	fmt.Println("result", r.Interface() == any((<-chan int)(nil)), ok)
	r = reflect.ValueOf(T{}).Method(0).Call(nil)[0]
	fmt.Println("method result", r.Interface() == any((<-chan int)(nil)))
	r = reflect.ValueOf(I(T{})).MethodByName("Get").Call(nil)[0]
	fmt.Println("method by name", r.Interface() == any(f()))
	p := &s[1]
	fmt.Println("pointer", reflect.ValueOf(p).Elem().Interface() == any(s[0]))
	var u <-chan int
	fmt.Println("pointer var", reflect.ValueOf(&u).Elem().Interface() == any(u))
	fmt.Println("new", reflect.New(reflect.TypeOf(u)).Elem().Interface() == any(u))
	fmt.Println("indirect", reflect.Indirect(reflect.ValueOf(new(<-chan int))).Interface() == any(u))
	k := map[<-chan int]int{nil: 1}
	fmt.Println("key", reflect.ValueOf(k).MapKeys()[0].Interface() == any(u))
	fmt.Println("make func", reflect.MakeFunc(reflect.TypeOf(f), func([]reflect.Value) []reflect.Value { return []reflect.Value{reflect.Zero(reflect.TypeOf(u))} }).Call(nil)[0].Interface() == any(u))
	fmt.Println("anys", reflect.ValueOf([]any{u}).Index(0).Interface() == any(u))
	two := make([]chan int, 1)
	fmt.Println("two-way", reflect.ValueOf(two).Index(0).Interface() == any((chan int)(nil)), reflect.ValueOf(two).Index(0).Interface() == any(u))
	st := []struct{ C <-chan int }{{}}
	fmt.Println("slice of struct", reflect.ValueOf(st).Index(0).Field(0).Interface() == any(u))
}
