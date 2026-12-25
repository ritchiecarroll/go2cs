package main

import "fmt"

type keyed[K comparable] interface{ Key() K }

type part struct{ no int }

func (p *part) Key() int { return p.no }

func keys[K comparable, P keyed[K]](ps ...P) (out []K) {
	for _, p := range ps {
		out = append(out, p.Key())
	}
	return
}

func index[K comparable, V any, P interface {
	Key() K
	*V
}](vs []V) map[K]V {
	m := map[K]V{}
	for i := range vs {
		m[P(&vs[i]).Key()] = vs[i]
	}
	return m
}

func main() {
	fmt.Println(keys[int](&part{1}, &part{2}))
	fmt.Println(keys(&part{3}))
	fmt.Println(index[int]([]part{{4}, {5}}))
}
