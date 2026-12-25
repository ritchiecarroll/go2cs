package main

import "fmt"

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", fmt.Sprint(r))
		}
	}()
	f()
}

type list []struct{ N int }
type named struct{ Items []struct{ N int } }
type pair[T any] struct{ A, B T }

func a() any { return struct{ L list }{list{{1}}} }
func b() any { return struct{ P named }{named{[]struct{ N int }{{2}}}} }
func c() any { return struct{ P pair[int] }{pair[int]{1, 2}} }
func d() any { return struct{ P pair[struct{ N int }] }{pair[struct{ N int }]{struct{ N int }{1}, struct{ N int }{2}}} }
func e() any {
	return struct {
		Err  error
		Opts []func(int)
		M    map[string][]any
	}{fmt.Errorf("x"), []func(int){nil}, map[string][]any{"a": {1}}}
}
func f() any { return struct{ C <-chan int }{make(chan int)} }
func g() any {
	return struct {
		N int `json:"n"`
	}{1}
}
func h() any { return struct{ M map[string]<-chan struct{ N int } }{map[string]<-chan struct{ N int }{"a": nil}} }
func i() any { return &struct{ N int }{1} }

func main() {
	try("a", func() { v, ok := a().(struct{ L list }); fmt.Println("a", ok, v) })
	try("b", func() { v, ok := b().(struct{ P named }); fmt.Println("b", ok, v) })
	try("c", func() { v, ok := c().(struct{ P pair[int] }); fmt.Println("c", ok, v) })
	try("d", func() { v, ok := d().(struct{ P pair[struct{ N int }] }); fmt.Println("d", ok, v) })
	try("e", func() {
		v, ok := e().(struct {
			Err  error
			Opts []func(int)
			M    map[string][]any
		})
		fmt.Println("e", ok, v.Err, len(v.Opts), v.M)
	})
	try("f", func() { _, ok := f().(struct{ C chan int }); fmt.Println("f", ok) })
	try("f2", func() { _, ok := f().(struct{ C <-chan int }); fmt.Println("f2", ok) })
	try("g", func() { _, ok := g().(struct{ N int }); fmt.Println("g", ok) })
	try("h", func() { _, ok := h().(struct{ M map[string]chan struct{ N int } }); fmt.Println("h", ok) })
	try("i", func() { _, ok := i().(struct{ N int }); fmt.Println("i", ok) })
	try("j", func() { fmt.Println("j", g().(struct{ M int })) })
	seen := map[string]int{}
	for _, v := range []any{a(), b(), c(), e(), f(), g(), i(), 1, "s", nil} {
		switch v.(type) {
		case struct{ L list }:
			seen["a"]++
		case struct{ P named }:
			seen["b"]++
		case struct {
			N int `json:"n"`
		}:
			seen["g"]++
		case struct{ N int }:
			seen["n"]++
		case nil:
			seen["nil"]++
		default:
			seen["other"]++
		}
	}
	fmt.Println(seen)
}
