package main

import "fmt"

type perm[S ~[]E, E any] struct{ slice S }

func (g *perm[S, E]) value(k uint64) S {
	s := append(S(nil), g.slice...)
	n := len(s)
	for i := 0; i < n-1; i++ {
		j := int(k % uint64(n))
		s[i], s[j] = s[j], s[i]
	}
	return s
}

type my []int

func swap[S ~[]E, E any](s S, i uint64, j uint8) { s[int(i)], s[int(j)] = s[int(j)], s[int(i)] }
func cut[S ~[]E, E any](s S, j uint64) S         { return s[1:int(j)] }
func cut3[S ~[]E, E any](s S, j uint8) S         { return s[int(j):int(j):int(j)] }
func add[S ~[]E, E int | float64](s S, i uint32) { s[int(i)] += 2; s[int(i)]++ }
func addr[S ~[]E, E any](s S, i uint16) *E       { return &s[int(i)] }

func main() {
	fmt.Println((&perm[my, int]{my{1, 2, 3}}).value(4), (&perm[[]string, string]{[]string{"a", "b"}}).value(1))
	x := my{1, 2, 3}
	swap(x, 0, 2)
	fmt.Println(x, cut(x, 2), cap(cut3(x, 1)))
	add(x, 1)
	*addr(x, 2) = 9
	fmt.Println(x)
	defer func() { fmt.Println(recover()) }()
	swap(x, 1<<40, 0)
}
