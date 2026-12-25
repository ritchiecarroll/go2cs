package main

import (
	"fmt"
	"reflect"
	"sync"
)

type two[V any] struct {
	mu sync.Mutex
	v  V
}

func (t *two[V]) pin(f func(*V)) [2]V {
	t.mu.Lock()
	defer t.mu.Unlock()
	f(&t.v)
	return [2]V{t.v, t.v}
}

type outer[V any] struct {
	two[V]
	n int
}

type plain struct {
	two[int]
}

func apply(f func(int) int) [3]int { return [3]int{f(1)} }

func main() {
	var o outer[int]
	var p plain
	set := func(p *int) { *p += 5 }
	fmt.Println(o.pin(set), p.pin(set))
	t := reflect.TypeOf(apply)
	try := func(name string, f func() any) {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println(name, "PANIC", r)
			}
		}()
		fmt.Println(name, f())
	}
	try("string", func() any { return t.String() })
	try("in", func() any { return t.In(0).NumIn() })
	try("eq", func() any { return t == reflect.TypeOf(func(f func(int) int) [3]int { return [3]int{} }) })
	try("call", func() any {
		return reflect.ValueOf(apply).Call([]reflect.Value{reflect.ValueOf(func(i int) int { return i })})[0].Index(0).Int()
	})
	try("len", func() any { return t.Out(0).Len() })
	fmt.Printf("%T\n", apply)
}
