package main

import (
	"fmt"
	"sort"
)

type Keyed interface {
	comparable
	Key() string
}

type ID int

func (i ID) Key() string { return fmt.Sprint("k", int(i)) }

type Pt struct{ X, Y int }

func (p Pt) Key() string { return fmt.Sprint(p.X, ",", p.Y) }

type Index[K Keyed] struct{ m map[K]int }

func NewIndex[K Keyed]() *Index[K] { return &Index[K]{m: map[K]int{}} }

func (ix *Index[K]) Add(k K) { ix.m[k]++ }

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
		out = append(out, k.Key())
	}
	sort.Strings(out)
	return out
}

func main() {
	c := Count([]ID{1, 2, 1})
	fmt.Println(c[1], c[2], Keys(c))
	ix := NewIndex[Pt]()
	ix.Add(Pt{1, 2})
	ix.Add(Pt{1, 2})
	fmt.Println(ix.m[Pt{1, 2}], Keys(ix.m))
}
