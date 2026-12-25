package main

import (
	"fmt"
)

type key interface{ Low() string }
type smallKey struct{ s string }

func (k *smallKey) Low() string { return k.s }

type holder[E key] interface{ Key() E }
type pocket struct{ k *smallKey }

func (p *pocket) Key() *smallKey       { return p.k }
func size[E key, D holder[E]](d D) int { return len(d.Key().Low()) }
func main()                            { fmt.Println(size[*smallKey](&pocket{&smallKey{"abc"}})) }
