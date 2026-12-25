package main

import "fmt"

type key interface{ ID() int }
type smallKey struct{ n int }

func (s *smallKey) ID() int { return s.n }

type holder[E key] interface{ Key() E }
type pocket struct{ k *smallKey }

func (p *pocket) Key() *smallKey { return p.k }

func fill[E key, D holder[E]](dst map[string]E, d D) { dst["a"] = d.Key() }

func main() { m := map[string]*smallKey{}; fill(m, &pocket{&smallKey{4}}); fmt.Println(m["a"].ID()) }
