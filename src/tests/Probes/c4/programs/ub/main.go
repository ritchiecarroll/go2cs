package main

import "fmt"

func call(n int) error { fmt.Print("call ", n, "; "); return nil }

func try(n string, f func()) {
	defer func() { fmt.Println(n, recover() != nil) }()
	f()
}

func g[T any](v T, c func() T) { a := [2]T{any(v).(T), c()}; _ = a }

func main() {
	var v any
	var m map[string]*int
	s := []int{1}
	i := 5
	try("array", func() { a := [2]error{v.(error), call(1)}; _ = a })
	try("generic", func() { g[error](nil, func() error { return call(2) }) })
	try("args", func() { fmt.Sprint(v.(error), call(3)) })
	try("index", func() { fmt.Sprint(s[i], call(4)) })
	try("nil", func() { fmt.Sprint(*m["a"], call(5)) })
}
