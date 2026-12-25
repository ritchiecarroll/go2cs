package main

import "fmt"

type C struct{ n string }

func (c *C) Close() error { fmt.Println("close", c.n); return nil }
func (c C) Show()         { fmt.Println("show", c.n) }
func (c *C) Quiet()       { fmt.Println("quiet", c.n) }

type closer interface{ Close() error }
type in struct{ closer }
type mid struct{ in }
type srv struct {
	mid
	pv *C
	f  func()
	m  M
	p  *C
	s  S
}
type M map[string]int

func (m M) Len() { fmt.Println("len", len(m)) }

type S []int

func (s S) Len() { fmt.Println("slen", len(s)) }

type emb struct{ *C }

func (s *srv) twice(o closer) { defer s.Close(); s.closer = o }
func (s *srv) nilpv() {
	defer func() { fmt.Println("r", recover() != nil) }()
	func() { defer s.pv.Show(); fmt.Println("body") }()
}
func (s *srv) fn()    { defer s.f(); s.f = func() { fmt.Println("f2") } }
func (s *srv) mp()    { defer s.m.Len(); s.m = M{"a": 1, "b": 2} }
func (s *srv) sl()    { defer s.s.Len(); s.s = S{1, 2, 3} }
func (s *srv) q(o *C) { defer s.p.Quiet(); s.p = o }
func (e *emb) x(o *C) { defer e.Quiet(); e.C = o }
func (e *emb) y(o *C) { defer e.Show(); e.C = o }
func main() {
	s := &srv{mid: mid{in{&C{"i1"}}}, f: func() { fmt.Println("f1") }, m: M{}, p: &C{"p1"}}
	s.twice(&C{"i2"})
	s.nilpv()
	s.fn()
	s.mp()
	s.sl()
	s.q(&C{"p2"})
	e := &emb{&C{"e1"}}
	e.x(&C{"e2"})
	e.y(&C{"e3"})
}
