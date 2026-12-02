package main

import "fmt"

type Pair [2]int

func (p Pair) Key() int { return p[0] }

type Name [2]int

func (n Name) Key() string { return fmt.Sprint(n[0], "-", n[1]) }

type holder[K comparable, T interface {
	~[2]int
	Key() K
}] struct {
	v T
	m map[K]T
}

func (h *holder[K, T]) put(v T) {
	if h.m == nil {
		h.m = map[K]T{}
	}
	h.m[v.Key()] = v
	h.v = v
}

func keyOne[K comparable, T interface {
	~[2]int
	Key() K
}](v T) (K, int) {
	return v.Key(), len(v)
}

func apply[K comparable, T interface {
	~[2]int
	Key() K
}](f func(T) (K, int), v T) K {
	k, _ := f(v)
	return k
}

func main() {
	var h holder[int, Pair]
	h.put(Pair{4, 5})
	fmt.Println(h.v, len(h.m), h.m[4])
	hn := &holder[string, Name]{}
	hn.put(Name{6, 7})
	fmt.Println(hn.v.Key(), hn.m["6-7"])
	f := keyOne[int, Pair]
	fmt.Println(f(Pair{8, 9}))
	fmt.Println(apply(keyOne[string, Name], Name{1, 2}))
}
