package main

import (
	"fmt"
	"reflect"
)

type M1 map[string][2]int8
type M2 M1

type box struct{ c chan<- int }

func pair() (int, int) { return 1, 2 }
func sum(a, b int) int { return a + b }

func keep[E any](a E) E {
	var v E = a
	p := &v
	*p = a
	return v
}

func take(c chan<- int, r <-chan int) string { return "ok" }

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	fmt.Println(n, f())
}

func main() {
	try("mapkey", func() any { m := map[string]int{}; b := []byte("k"); m[string(b)] += sum(pair()); return m })
	try("defined", func() any { return reflect.TypeFor[M2]() == reflect.TypeOf(M2{}) })
	try("defined2", func() any { return map[reflect.Type]int{reflect.TypeFor[M2](): 1}[reflect.TypeOf(M2{"a": {}})] })
	try("zero", func() any { return keep([2]int{1, 2}) })
	try("dir1", func() any { return reflect.TypeOf((*chan<- int)(nil)).Elem() })
	try("dir2", func() any { return reflect.TypeFor[<-chan int]().ChanDir() })
	try("call", func() any {
		c := make(chan int)
		return reflect.ValueOf(take).Call([]reflect.Value{reflect.ValueOf((chan<- int)(c)), reflect.ValueOf((<-chan int)(c))})[0]
	})
	try("set", func() any {
		var b box
		c := make(chan<- int)
		f := reflect.New(reflect.TypeOf(b)).Elem()
		return f.Field(0).Type().String() + fmt.Sprint(reflect.TypeOf(c).AssignableTo(f.Field(0).Type()))
	})
}
