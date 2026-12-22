package main

import "fmt"

func minOf[T Lesser[T]](s []T) T {
	m := s[0]
	for _, v := range s[1:] {
		if v.Less(m) {
			m = v
		}
	}
	return m
}

func sortAll[T Lesser[T]](s []T) {
	for i := range s {
		for j := i; j > 0 && s[j].Less(s[j-1]); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func keep[T Lesser[T]](a, b T) []T { return []T{a, b} }

func each[T Lesser[T]](s []T, f func(T)) {
	for _, v := range s {
		f(v)
	}
}

// last takes its elements as a variadic list.
func last[T Lesser[T]](first T, rest ...T) T {
	for _, v := range rest {
		if first.Less(v) {
			first = v
		}
	}
	return first
}

type num int

func (a num) Less(b num) bool { return a < b }

func overSlices() {
	s := []*node{{3}, {1}, {2}}
	fmt.Println(minOf(s).n)
	sortAll(s)
	fmt.Println(s[0].n, s[1].n, s[2].n)
	k := keep(s[0], s[1])
	fmt.Println(len(k), k[1].n)
	each(s, func(p *node) { fmt.Println(p.n) })
	m := []num{3, 1, 2}
	sortAll(m)
	fmt.Println(minOf(m), m)
	fmt.Println(last(s[0], s...) == s[2], last(num(2), 5, 4))
}
