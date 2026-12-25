package main

import "fmt"

type key interface{ ID() int }
type smallKey struct{ n int }

func (s *smallKey) ID() int { return s.n }

type holder[E key] interface{ Key() E }
type ppocket struct{ k *smallKey }

func (p *ppocket) Key() *smallKey { return p.k }

func size2[E key, D holder[E]](d D) int { return d.Key().ID() }
func size[E key](h holder[E]) int       { return h.Key().ID() }

func main() {
	k := &smallKey{4}
	fmt.Println(size2[*smallKey](&ppocket{k}), size[*smallKey](&ppocket{k}))
}
