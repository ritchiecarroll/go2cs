package main

import (
	"fmt"
	"sort"
)

type ID int

func (i ID) Key() string { return fmt.Sprint("k", int(i)) }
func (i ID) Extra() int  { return int(i) * 2 }

type Pt struct{ x, y int }

func (p Pt) Key() string { return fmt.Sprint(p.x, ":", p.y) }
func (p Pt) Extra() int  { return p.x + p.y }

type Ref struct{ n int }

func (r *Ref) Key() string { return fmt.Sprint("r", r.n) }

type Keyed interface {
	comparable
	Key() string
}

type Keyed2 interface {
	Keyed
	Extra() int
}

type Ordered3 interface {
	Key() string
	comparable
	fmt.Stringer
}

func (i ID) String() string { return "ID" }

func First[K Keyed](k K) string { return k.Key() }

func Uniq[K Keyed](ks ...K) []string {
	seen := map[K]bool{}
	var out []string
	for _, k := range ks {
		if !seen[k] {
			seen[k] = true
			out = append(out, k.Key())
		}
	}
	sort.Strings(out)
	return out
}

func Sum2[K Keyed2](ks ...K) int {
	m := map[K]int{}
	for _, k := range ks {
		m[k] += k.Extra()
	}
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}

func Three[K Ordered3](a, b K) string {
	if a == b {
		return a.String()
	}
	return a.Key() + b.Key()
}

type Set[K Keyed] struct{ m map[K]int }

func (s *Set[K]) Add(k K) {
	if s.m == nil {
		s.m = map[K]int{}
	}
	s.m[k]++
}

func (s *Set[K]) Keys() []string {
	var out []string
	for k, n := range s.m {
		out = append(out, fmt.Sprint(k.Key(), "x", n))
	}
	sort.Strings(out)
	return out
}

func main() {
	fmt.Println(First(ID(1)), First(Pt{1, 2}), Uniq(ID(2), ID(1), ID(2)), Uniq(Pt{1, 2}, Pt{1, 2}, Pt{3, 4}))
	fmt.Println(Sum2(ID(1), ID(1), ID(3)), Sum2(Pt{1, 2}, Pt{1, 2}))
	fmt.Println(Three(ID(1), ID(1)), Three(ID(1), ID(2)))
	var s Set[Pt]
	s.Add(Pt{1, 2})
	s.Add(Pt{1, 2})
	s.Add(Pt{0, 0})
	fmt.Println(s.Keys())
	r := &Ref{8}
	fmt.Println(First(r), Uniq(r, r, &Ref{9}))
}
