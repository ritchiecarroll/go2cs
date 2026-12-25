// Inside a method: the receiver's type parameters named like C# keywords beside labels, fields, literal keys,
// closure parameters, locals and a local type of those names.
package main

import "fmt"

type item struct {
	aa, cc int
	bb  string
}

type q[aa any, bb comparable] struct {
	aa     []aa
	bb map[bb]int
	item
}

func (s *q[aa, bb]) run(vs []aa, k bb) (cc int) {
aa:
	for i, v := range vs {
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue aa
			}
			if i == 2 {
				break aa
			}
			s.aa = append(s.aa, v)
			cc++
		}
	}
	it := item{aa: 1, cc: cc, bb: "o"}
	s.item = it
	s.item.aa += s.item.cc
	if s.bb == nil {
		s.bb = map[bb]int{}
	}
	s.bb[k] = it.aa
	f := func(aa int, bb string) string { return fmt.Sprint(aa, bb) }
	{
		aa := len(vs)
		bb := "local"
		m := map[string]int{bb: aa}
		cc += m[bb]
		_ = f(aa, bb)
	}
	type pair struct {
		aa     aa
		bb bb
	}
	x := pair{aa: vs[0], bb: k}
	var zero aa
	switch any(zero).(type) {
	case aa:
		cc += 100
	}
	fmt.Println(f(1, "o"), x.aa, x.bb, len(s.aa), s.bb[k], s.item)
	goto bb
bb:
	return cc
}

func (s q[aa, bb]) in2() ([]aa, int) { return s.aa, len(s.bb) }

func main() {
	s := &q[string, int]{}
	fmt.Println(s.run([]string{"a", "b", "c", "d"}, 7))
	fmt.Println(s.in2())
	t := q[float64, string]{}
	fmt.Println(t.run([]float64{1.5}, "k"), t.aa, t.bb, t.item.bb)
}
