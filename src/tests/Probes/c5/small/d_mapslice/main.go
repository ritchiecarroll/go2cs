package main

import "fmt"

type M map[string]int

func (m M) Len() { fmt.Println("len", len(m)) }

type S []int

func (s S) Len() { fmt.Println("slen", len(s)) }

type srv struct {
	m M
	s S
}

func (s *srv) mp() { defer s.m.Len(); s.m = M{"a": 1, "b": 2} }
func (s *srv) sl() { defer s.s.Len(); s.s = S{1, 2, 3} }
func main()        { s := &srv{m: M{}}; s.mp(); s.sl() }
