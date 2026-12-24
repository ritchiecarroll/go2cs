package main

import (
	"fmt"
	"reflect"
)

func two(a [2]int) int      { return 200 + a[0] }
func three(a [3]int) int    { return 300 + a[0] }
func recv(c <-chan int) int { return 400 + cap(c) }
func send(c chan<- int) int { return 500 + cap(c) }

func try(n string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "panic", e)
		}
	}()
	f()
}

func main() {
	w2 := reflect.TypeOf(struct{ F func([2]int) int }{})
	w3 := reflect.TypeOf(struct{ F func([3]int) int }{})
	wr := reflect.TypeOf(struct{ F func(<-chan int) int }{})
	of := func(f any) reflect.Type {
		return reflect.StructOf([]reflect.StructField{{Name: "F", Type: reflect.TypeOf(f)}})
	}
	s2, s3, sr, ss := of(two), of(three), of(recv), of(send)
	fmt.Println(s2 == w2, s3 == w3, s2 == s3, w2 == w3, sr == wr, sr == ss, s2, s3, sr, ss)
	for i, s := range []reflect.Type{s2, s3, w3, sr, ss} {
		f := []any{two, three, three, recv, send}[i]
		fmt.Println(s.Field(0).Type == reflect.TypeOf(f))
		v := reflect.New(s).Elem()
		v.Field(0).Set(reflect.ValueOf(f))
		x := v.Field(0).Interface()
		fmt.Printf("%T %T\n", x, f)
		_, a := x.(func([2]int) int)
		_, b := x.(func([3]int) int)
		_, c := x.(func(<-chan int) int)
		_, d := x.(func(chan<- int) int)
		fmt.Println(a, b, c, d)
		try("three", func() { fmt.Println(x.(func([3]int) int)([3]int{1, 2, 3})) })
		fmt.Println(reflect.ValueOf(x).Call([]reflect.Value{reflect.Zero(reflect.TypeOf(x).In(0))})[0])
		_, e := v.Interface().(struct{ F func([2]int) int })
		_, g := v.Interface().(struct{ F func([3]int) int })
		fmt.Println(e, g, v.Type())
	}
	for _, t := range []reflect.Type{reflect.TypeOf([]func([2]int) int{}), reflect.TypeOf(map[string]func(<-chan int) int{}), reflect.TypeOf(new(func([3]int) int))} {
		s := reflect.StructOf([]reflect.StructField{{Name: "G", Type: t, Tag: "x"}, {Name: "N", Type: reflect.TypeOf(0)}})
		fmt.Println(s, s.Field(0).Type == t, s.Field(0).Type.Elem() == t.Elem(), reflect.New(s).Elem().Field(0).Type() == t)
	}
	fmt.Println(reflect.TypeOf(func(*[2]int, [][2]int, map[string][2]int) int { return 0 }))
}
