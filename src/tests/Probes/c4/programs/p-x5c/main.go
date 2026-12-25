package main

import "fmt"

func fc() any { return struct{ A []struct{ N int } }{[]struct{ N int }{{1}}} }
func fd() any { return struct{ F func([2]int) }{func([2]int) {}} }
func fe() any { return struct{ F []chan<- int }{nil} }
func fm() any { return struct{ F map[string]map[string][2]int }{nil} }

type T any

func fg() any { return struct{ F []any }{nil} }
func fn() any { return struct{ A []struct{ N int } }{} }

func try(n string, f func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC", r) } }()
	f()
}

func main() {
	try("ref", func() { v, ok := fc().(struct{ A []struct{ N int } }); fmt.Println(v, ok) })
	try("nil", func() { v, ok := fn().(struct{ A []struct{ N int } }); fmt.Println(v, ok) })
	_, ok3 := fd().(struct{ F func([3]int) })
	_, ok4 := fe().(struct{ F []chan int })
	_, ok5 := fg().(struct{ F []T })
	_, ok6 := fm().(struct{ F map[string]map[string][3]int })
	fmt.Println(ok3, ok4, ok5, ok6)
}
