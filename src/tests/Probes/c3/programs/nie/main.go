package main

import "math"

type T struct{ c []int }

type runtimeError interface {
	error
	RuntimeError()
}

type stringer interface{ String() string }

func try(name string, f func()) {
	defer func() {
		v := recover()
		err, ok := v.(error)
		_, isRuntime := v.(runtimeError)
		_, isString := v.(string)
		print(name, ": error ", ok, " runtime ", isRuntime, " string ", isString, " ")
		if ok {
			println(err.Error())
		} else {
			println()
		}
		switch x := v.(type) {
		case string:
			println("  arm string", x)
		case error:
			println("  arm error", x.Error())
		default:
			println("  arm other")
		}
	}()
	f()
}

func main() {
	s := []int{1, 2}
	n, z, neg := 5, 0, -1
	var a any = 3
	var na any
	var m map[string]int
	var p *T
	var c chan int
	var e error
	try("index", func() { _ = s[n] })
	try("index neg", func() { _ = s[neg] })
	try("slice", func() { _ = s[n:] })
	try("slice cap", func() { _ = s[:n] })
	try("array conv", func() { _ = [4]int(s) })
	try("divide", func() { _ = n / z })
	try("nil", func() { _ = p.c })
	try("nil func", func() { var f func(); f() })
	try("nil iface", func() { _ = e.Error() })
	try("nil map", func() { m["a"] = 1 })
	try("assert", func() { _ = a.(string) })
	try("assert nil", func() { _ = na.(string) })
	try("assert iface", func() { _ = a.(stringer) })
	try("unhashable", func() { m := map[any]int{1: 1}; m[T{}] = 1 })
	try("uncomparable", func() { var x any = []int{}; _ = x == x })
	try("make", func() { _ = make([]int, neg) })
	try("make chan", func() { _ = make(chan int, neg) })
	try("close nil", func() { close(c) })
	try("close twice", func() { c := make(chan int); close(c); close(c) })
	try("send closed", func() { c := make(chan int, 1); close(c); c <- 1 })
	try("shift", func() { _ = 1 << neg })
	try("panic nil", func() { panic(nil) })
	try("panic string", func() { panic("mine") })
	println(math.Sqrt(4) == 2)
	defer func() { panic(recover()) }()
	_ = s[n]
}
