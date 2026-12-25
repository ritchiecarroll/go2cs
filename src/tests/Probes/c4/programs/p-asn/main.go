package main

import "fmt"

type Box[T any] struct{ ch chan T }

func (b *Box[T]) made() any   { return make([]T, 1)[0] }
func (b *Box[T]) recv() any   { c := make(chan T); close(c); return <-c }
func (b *Box[T]) recvB() any  { return <-b.ch }
func (b *Box[T]) nils() any   { var s []T; return s }
func (b *Box[T]) empty() any  { return []T{} }
func (b *Box[T]) emap() any   { return map[string]T{} }
func (b *Box[T]) nmap() any   { var m map[string]T; return m }
func (b *Box[T]) nptr() any   { var p *T; return p }
func (b *Box[T]) mkch() any   { return make(chan T) }
func toAny[T any](v T) any    { return v }
func Made[T any]() any        { return make([]T, 1)[0] }
func Nils[T any]() any        { var s []T; return s }
func nilsF[T any]() any       { var s []T; return s }
func npF[T any]() any         { var p *T; return p }
func mkF[T any]() any         { return make(chan T) }
func emF[T any]() any         { return map[string]T{} }
func try(n string, f func() bool) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "panic") } }()
	fmt.Println(n, f())
}
func a2(v any) bool  { _, ok := v.([2]int); return ok }
func s2(v any) bool  { _, ok := v.([][2]int); return ok }
func m2(v any) bool  { _, ok := v.(map[string][2]int); return ok }
func p2(v any) bool  { _, ok := v.(*[2]int); return ok }
func c2(v any) bool  { _, ok := v.(chan [2]int); return ok }

type W struct{ s [][3]int; m map[string][3]int; p *[3]int; c chan [3]int }

func main() {
	b := &Box[[3]int]{make(chan [3]int)}
	close(b.ch)
	try("made", func() bool { return a2(b.made()) })
	try("recv", func() bool { return a2(b.recv()) })
	try("recvB", func() bool { return a2(b.recvB()) })
	try("nils", func() bool { return s2(b.nils()) })
	try("empty", func() bool { return s2(b.empty()) })
	try("emap", func() bool { return m2(b.emap()) })
	try("nmap", func() bool { return m2(b.nmap()) })
	try("nptr", func() bool { return p2(b.nptr()) })
	try("mkch", func() bool { return c2(b.mkch()) })
	try("Made", func() bool { return a2(Made[[3]int]()) })
	try("Nils", func() bool { return s2(Nils[[3]int]()) })
	try("nilsF", func() bool { return s2(nilsF[[3]int]()) })
	try("npF", func() bool { return p2(npF[[3]int]()) })
	try("mkF", func() bool { return c2(mkF[[3]int]()) })
	try("emF", func() bool { return m2(emF[[3]int]()) })
	var s [][3]int
	var p *[3]int
	var m map[string][3]int
	var c chan [3]int
	try("any s", func() bool { return s2(toAny(s)) })
	try("any p", func() bool { return p2(toAny(p)) })
	try("any m", func() bool { return m2(toAny(m)) })
	try("any c", func() bool { return c2(toAny(c)) })
	var w W
	try("W", func() bool { return s2(w.s) || m2(w.m) || p2(w.p) || c2(w.c) })
	fs := []func() any{func() any { return s }, func() any { return c }}
	try("lit", func() bool { return s2(fs[0]()) || c2(fs[1]()) })
	var ss [][][3]int = [][][3]int{nil, {}}
	try("nested", func() bool { _, ok := any(ss).([][][2]int); return ok })
	ss = append(ss[:0:0], nil)
	try("nested app", func() bool { _, ok := any(ss).([][][2]int); return ok })
	mm := map[string][][3]int{"a": nil}
	try("map nested", func() bool { _, ok := any(mm).(map[string][][2]int); return ok })
	cc := make(chan [][3]int, 1)
	cc <- nil
	try("chan nested", func() bool { return s2(<-cc) })
	try("chan of", func() bool { _, ok := any(cc).(chan [][2]int); return ok })
	pp := &s
	try("ptr nested", func() bool { _, ok := any(pp).(*[][2]int); return ok })
	type st struct{ N int }
	x := any(struct{ In struct{ A int } }{})
	_, ok := x.(struct{ In struct{ B int } })
	fmt.Println("lit", ok)
	y := any([]struct{ In struct{ A int } }{})
	_, ok = y.([]struct{ In struct{ B int } })
	fmt.Println("lit2", ok)
}
