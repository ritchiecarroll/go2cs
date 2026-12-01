package main

import (
	"fmt"
	"sort"
)

type Keyed interface {
	comparable
	Key() string
}

type user struct {
	id   int
	name string
}

func (u user) Key() string { return fmt.Sprintf("%s#%d", u.name, u.id) }

func Index[T Keyed](xs []T) map[T]string {
	m := map[T]string{}
	for _, x := range xs {
		m[x] = x.Key()
	}
	return m
}

func Dedup[T comparable](xs []T) []T {
	seen := map[T]bool{}
	var r []T
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			r = append(r, x)
		}
	}
	return r
}

func main() {
	us := []user{{1, "a"}, {2, "b"}, {1, "a"}}
	m := Index(us)
	var ks []string
	for _, v := range m {
		ks = append(ks, v)
	}
	sort.Strings(ks)
	fmt.Println(len(m), ks)
	fmt.Println(Dedup(us), Dedup([]string{"x", "y", "x"}), Dedup([]any{1, "1", 1, nil, nil}))
}
