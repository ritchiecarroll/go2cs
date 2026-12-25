package main

import (
	"fmt"
	"sort"
)

// A constraint that embeds comparable beside a method: its type parameter is a map key and has a method.
type Keyed interface {
	comparable
	lock() string
}

type ID int

func (i ID) lock() string { return fmt.Sprint("k", int(i)) }

type Pt struct{ X, Y int }

func (p Pt) lock() string { return fmt.Sprint(p.X, ",", p.Y) }

type Index[K Keyed] struct{ m map[K]int }

func NewIndex[K Keyed]() *Index[K] { return &Index[K]{m: map[K]int{}} }

func (ix *Index[K]) Add(k K) { ix.m[k]++ }

func (ix *Index[K]) Labels() []string { return Keys(ix.m) }

func Count[K Keyed](ks []K) map[K]int {
	m := make(map[K]int)
	for _, k := range ks {
		m[k]++
	}
	return m
}

func Keys[K Keyed](m map[K]int) []string {
	var out []string
	for k := range m {
		out = append(out, k.lock())
	}
	sort.Strings(out)
	return out
}

func Has[K Keyed](m map[K]int, k K) (string, bool) {
	_, ok := m[k]
	return k.lock(), ok
}

// comparable reached through an embedded constraint.
type Keyed2 interface {
	Keyed
	event() int
}

func (i ID) event() int { return int(i) * 2 }

func Sum2[K Keyed2](ks ...K) int {
	seen := map[K]bool{}
	sum := 0
	for _, k := range ks {
		if !seen[k] {
			seen[k] = true
			sum += k.event()
		}
	}
	return sum
}

func main() {
	c := Count([]ID{1, 2, 1})
	fmt.Println(c[1], c[2], Keys(c))
	fmt.Println(Has(c, 2))
	fmt.Println(Has(c, ID(5)))
	ix := NewIndex[Pt]()
	ix.Add(Pt{1, 2})
	ix.Add(Pt{1, 2})
	ix.Add(Pt{0, 0})
	fmt.Println(ix.m[Pt{1, 2}], ix.Labels())
	fmt.Println(Sum2(ID(2), ID(3), ID(2)), Sum2[ID](ID(3)))
}
