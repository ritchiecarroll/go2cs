package main

import "fmt"

type key interface{ ID() int }
type smallKey struct{ n int }

func (s *smallKey) ID() int { return s.n }

type holder[E key] interface{ Key() E }
type pocket struct{ k *smallKey }
type ppocket struct{ k *smallKey }

func (p pocket) Key() *smallKey   { return p.k }
func (p *ppocket) Key() *smallKey { return p.k }

func size[E key](h holder[E]) int                      { return h.Key().ID() }
func size2[E key, D holder[E]](d D) int                { return d.Key().ID() }
func fill[E key](dst map[string]E, d holder[E])        { dst["a"] = d.Key() }

func main() {
	k := &smallKey{4}
	fmt.Println(size[*smallKey](pocket{k}), size2[*smallKey](&ppocket{k}))
	m := map[string]*smallKey{}
	fill[*smallKey](m, pocket{k})
	fmt.Println(m["a"] == k)
}
