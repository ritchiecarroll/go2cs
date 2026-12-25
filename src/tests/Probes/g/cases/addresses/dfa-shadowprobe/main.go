package main

import "fmt"

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type In struct{ x C }

type St struct{ in In }

// a: an implicit address off a literal whose parameter shadows the enclosing pointer parameter.
func a(s *St) int { p := &func(s *St) *St { return s }(s).in.x; p.Inc(); return s.in.x.n }

// b: the same without the shadow.
func b(s *St) int { p := &func(q *St) *St { return q }(s).in.x; p.Inc(); return s.in.x.n }

// c: the shadowing literal called with no address taken, beside a field read.
func c(s *St) int { f := func(s *St) *St { return s }; _ = f(s); return s.in.x.n }

// d: the shadowing literal called, and the enclosing parameter's field address taken apart.
func d(s *St) int { _ = func(s *St) *St { return s }(s); p := &s.in.x; p.Inc(); return s.in.x.n }

func main() { fmt.Println(a(&St{}), b(&St{}), c(&St{}), d(&St{})) }

var gsh = &St{}

// e: the literal's parameter shadows a package variable, which is also its argument.
func e() int { p := &(*func(gsh *St) *St { return gsh }(gsh)).in.x; p.Inc(); return gsh.in.x.n }

func init() { fmt.Println("e", e()) }
