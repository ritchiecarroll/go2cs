package main

import "fmt"

type srv struct {
	f func()
	g func(int) int
}

func (s *srv) fn() { defer s.f(); s.f = func() { fmt.Println("f2") } }
func (s *srv) gn() { defer s.g(1); s.g = func(int) int { fmt.Println("g2"); return 0 } }
func main() {
	s := &srv{func() { fmt.Println("f1") }, func(int) int { fmt.Println("g1"); return 0 }}
	s.fn()
	s.gn()
}
