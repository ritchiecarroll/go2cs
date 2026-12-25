package main

import "fmt"

type perm[S ~[]E, E any] struct{ slice S }

func (g *perm[S, E]) value(k uint64) S {
	s := append(S(nil), g.slice...)
	n := len(s)
	for i := 0; i < n-1; i++ {
		j := k % uint64(n)
		s[i], s[j] = s[j], s[i]
		s[j] = s[j]
		_ = s[1:j]
	}
	return s
}

type my []int

func swap[S ~[]E, E any](s S, i uint64, j uint8) { s[i], s[j] = s[j], s[i] }

func main() {
	fmt.Println((&perm[my, int]{my{1, 2, 3}}).value(4), (&perm[[]string, string]{[]string{"a", "b"}}).value(1))
	x := my{1, 2, 3}
	swap(x, 0, 2)
	fmt.Println(x)
}
