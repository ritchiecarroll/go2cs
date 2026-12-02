package main

import "fmt"

type Pair [2]int

func (p Pair) Key() int { return p[0] }

func keyOne[K comparable, T interface {
	~[2]int
	Key() K
}](v T) (K, int) {
	return v.Key(), len(v)
}

func forward[K comparable, T interface {
	~[2]int
	Key() K
}](v T) K {
	k, _ := keyOne[K, T](v)
	return k
}

func viaK[K comparable](k K, f func(Pair) K) bool { return f(Pair{1, 2}) == k }

func main() {
	fmt.Println(forward[int](Pair{3, 4}))
	fmt.Println(viaK(1, func(p Pair) int { k, _ := keyOne[int](p); return k }))
}
