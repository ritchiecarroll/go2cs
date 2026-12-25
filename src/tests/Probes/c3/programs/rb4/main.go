package main

import "fmt"

type eface any
type T struct{}

func (T) Foo() {}

func leaf() any {
	return struct {
		Val  int
		Next *struct{ Val int }
	}{Val: 1}
}
func full() any {
	return struct {
		Val  int
		Next *struct{ Val int }
	}{1, &struct{ Val int }{2}}
}
func hook() any {
	return struct {
		N int
		F func(struct{ A int })
	}{N: 2}
}
func hook2() any {
	return struct {
		N int
		F func(struct{ A int })
	}{2, func(struct{ A int }) {}}
}
func ifs() any { return struct{ L []interface{ Foo() } }{[]interface{ Foo() }{T{}}} }
func ifm() any {
	return struct{ L map[string]interface{ Foo() } }{map[string]interface{ Foo() }{"a": T{}}}
}
func ifp() any { return struct{ L *interface{ Foo() } }{} }
func iff() any { return struct{ F func(interface{ Foo() }) }{func(interface{ Foo() }) {}} }
func ef() any  { return struct{ V []eface }{[]eface{1}} }
func fa() any  { return struct{ G func([2]int) }{func([2]int) {}} }
func sc() any  { return struct{ C []chan<- int }{} }
func mm() any  { return struct{ V map[string]map[string][2]int }{} }

func try(name string, f func() bool) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panicked")
		}
	}()
	fmt.Println(name, f())
}

func main() {
	try("nil pointer", func() bool {
		v, ok := leaf().(struct {
			Val  int
			Next *struct{ Val int }
		})
		return ok && v.Next == nil && v.Val == 1
	})
	try("nil func", func() bool {
		v, ok := hook().(struct {
			N int
			F func(struct{ A int })
		})
		return ok && v.F == nil && v.N == 2
	})
	try("func", func() bool {
		v, ok := hook2().(struct {
			N int
			F func(struct{ A int })
		})
		return ok && v.F != nil
	})
	try("slice of iface", func() bool { v, ok := ifs().(struct{ L []interface{ Foo() } }); return ok && len(v.L) == 1 })
	try("map of iface", func() bool { v, ok := ifm().(struct{ L map[string]interface{ Foo() } }); return ok && len(v.L) == 1 })
	try("nil ptr to iface", func() bool { v, ok := ifp().(struct{ L *interface{ Foo() } }); return ok && v.L == nil })
	try("func of iface", func() bool { v, ok := iff().(struct{ F func(interface{ Foo() }) }); return ok && v.F != nil })
	try("[]eface as []any", func() bool { _, ok := ef().(struct{ V []any }); return ok })
	try("func([2]int) as func([3]int)", func() bool { _, ok := fa().(struct{ G func([3]int) }); return ok })
	try("[]chan<- as []chan", func() bool { _, ok := sc().(struct{ C []chan int }); return ok })
	try("nested map dims", func() bool { _, ok := mm().(struct{ V map[string]map[string][3]int }); return ok })
}
