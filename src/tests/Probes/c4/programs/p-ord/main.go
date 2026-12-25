package main

import "fmt"

type key struct {
	g int
	s string
}
type S struct{ g int }

func (s *S) poke() int { s.g = 5; return 100 }

type loc struct{ n int }

func main() {
	k := 0
	m := map[int]int{0: 1, 1: 2}
	setK := func() int { k = 1; return 10 }
	fmt.Println(m[k] + setK())
	s := &S{}
	n := map[int]int{0: 1, 5: 2}
	fmt.Println(n[s.g] + s.poke())
	s.g = 0
	q := map[key]int{{0, "a"}: 1, {5, "a"}: 2}
	fmt.Println(q[key{s.g, "a"}] + s.poke())
	v := loc{1}
	set := func() int { v.n = 9; return 0 }
	fmt.Println(v, set())
	func() {
		mm := map[int]int{}
		var p *int
		defer func() { recover(); fmt.Println("map", len(mm)) }()
		mm[0], _ = 1, *p
	}()
	func() {
		mm := map[int]int{}
		var p *int
		defer func() { recover(); fmt.Println("single", len(mm)) }()
		mm[0] = *p
	}()
	func() {
		mm := map[int]int{}
		var p *S
		defer func() { recover(); fmt.Println("field", len(mm)) }()
		mm[0], p.g = 1, 2
	}()
}
