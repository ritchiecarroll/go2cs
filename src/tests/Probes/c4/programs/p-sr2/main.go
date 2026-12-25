package main

import (
	"fmt"
	"sync/atomic"
)

type conn struct {
	n    int
	hits atomic.Int64
}
type session struct{ *conn }
type handler struct{ session }

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	f()
	fmt.Println(n, "went on")
}
func viaVar() { var h handler; p := &h.n; _ = p }
func viaMV()  { var h handler; f := h.hits.Add; _ = f }
func viaPtr() { h := &handler{}; p := &h.n; _ = p }
func viaPtrMV() { h := &handler{}; f := h.hits.Add; _ = f }
func viaParam(h *handler) { p := &h.n; _ = p }
func use()    { var h handler; p := &h.n; *p = 1 }

func one() any  { return struct{ L []struct{ N int } }{[]struct{ N int }{{1}}} }
func two() any  { return struct{ P *struct{ N int } }{&struct{ N int }{1}} }
func thr() any  { return struct{ P map[string]struct{ N int } }{map[string]struct{ N int }{"a": {1}}} }
func a1() any { x, ok := one().(struct{ L []struct{ N int } }); return fmt.Sprint(x, ok) }
func a2() any { x, ok := two().(struct{ P *struct{ N int } }); return fmt.Sprint(x.P.N, ok) }
func a3() any { x, ok := thr().(struct{ P map[string]struct{ N int } }); return fmt.Sprint(x, ok) }
func fl1() any { return struct{ F func([2]int) }{} }
func ch1() any { return struct{ F []chan<- int }{} }

type T any

func an1() any { return struct{ F []T }{} }
func iface() any { return struct{ F []interface{ M() } }{make([]interface{ M() }, 1)} }

func main() {
	try("var", viaVar)
	try("mv", viaMV)
	try("ptr", viaPtr)
	try("ptr mv", viaPtrMV)
	try("param", func() { viaParam(&handler{}) })
	try("use", use)
	hp := &handler{}
	try("closure", func() { p := &hp.n; _ = p })
	try("a1", func() { fmt.Println(a1()) })
	try("a2", func() { fmt.Println(a2()) })
	try("a3", func() { fmt.Println(a3()) })
	_, ok := fl1().(struct{ F func([3]int) })
	_, ok2 := ch1().(struct{ F []chan int })
	_, ok3 := an1().(struct{ F []any })
	fmt.Println(ok, ok2, ok3)
	try("iface", func() { x, ok := iface().(struct{ F []interface{ M() } }); fmt.Println(len(x.F), ok) })
}
