package main

import "fmt"

func fa() any { return []struct{ X int }{{1}} }
func fb() any { return map[string]struct{ X int }{"a": {1}} }
func fc() any { return struct{ A []struct{ N int } }{[]struct{ N int }{{1}}} }
func fd() any { return struct{ F func([2]int) }{func([2]int) {}} }
func fe() any { return struct{ F []chan<- int }{nil} }

type T any

func fg() any { return struct{ F []any }{nil} }

func try(n string, f func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC", r) } }()
	f()
}

func main() {
	_, ok := fa().([]struct{ X int })
	_, ok2 := fb().(map[string]struct{ X int })
	fmt.Println(ok, ok2)
	try("ref", func() { v, ok := fc().(struct{ A []struct{ N int } }); fmt.Println(v, ok) })
	_, ok3 := fd().(struct{ F func([3]int) })
	_, ok4 := fe().(struct{ F []chan int })
	_, ok5 := fg().(struct{ F []T })
	fmt.Println(ok3, ok4, ok5)
}
