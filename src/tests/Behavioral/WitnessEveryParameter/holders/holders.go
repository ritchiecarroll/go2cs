// Package holders: a constraint over another type parameter, at a value and at a pointer.
package holders

import "fmt"

type key interface {
	comparable
	ID() int
}

type smallKey struct{ n int }

func (k *smallKey) ID() int { return k.n }

type holder[E key] interface{ Key() E }

type pocket struct{ k *smallKey }

func (p pocket) Key() *smallKey { return p.k }

type ptrPocket struct{ k *smallKey }

func (p *ptrPocket) Key() *smallKey { return p.k }

func size[E key, D holder[E]](d D) int { return d.Key().ID() }

func fill[E key, D holder[E]](dst map[string]E, d D) { dst["a"] = d.Key() }

// Run runs it.
func Run() {
	k := &smallKey{3}
	fmt.Println(size[*smallKey](pocket{k}))
	m := map[string]*smallKey{}
	fill(m, pocket{k})
	fmt.Println(m["a"] == k)
	fmt.Println(size[*smallKey](&ptrPocket{k}))
}
