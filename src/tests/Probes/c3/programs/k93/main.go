package main

import "fmt"

type I interface{ Foo() }
type T struct{ c []int }

func try(name string, f func()) {
	defer func() {
		v := recover()
		e, ok := v.(error)
		println(name, ok)
		if ok {
			println(e.Error())
		}
	}()
	f()
}

func main() {
	fmt.Print()
	var x any = 1
	try("assert iface", func() { _ = x.(I) })
	try("assert type", func() { _ = x.(string) })
	var z any = T{}
	try("compare", func() { println(z == z) })
	try("map key", func() { m := map[any]int{}; m[z] = 1 })
	var w any = struct {
		a int
		t T
	}{}
	try("nested key", func() { m := map[any]int{}; m[w] = 1 })
	var a [1]int
	i := 3
	try("index", func() { a[i%4] = 1 })
}
