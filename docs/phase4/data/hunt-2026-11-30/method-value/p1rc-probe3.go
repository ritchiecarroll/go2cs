package main

import "fmt"

type arr struct{ a [2]int }

func (x arr) First() int { return x.a[0] }

func main() {
	s := arr{a: [2]int{1, 2}}
	t := s
	t.a[0] = 5
	p := &s
	u := *p
	u.a[0] = 6
	f := p.First
	h := s.First
	p.a[0] = 9
	fmt.Println(s, t, u, f(), h())
}
