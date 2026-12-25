package main

import "fmt"

type key interface{ ID() int }
type smallKey struct{ n int }

func (s *smallKey) ID() int { return s.n }

type holder[E key] interface{ Key() E }
type pocket struct{ k *smallKey }

func (p *pocket) Key() *smallKey { return p.k }

func size[E key, D holder[E]](d D) int { d.Key(); return 1 }

func main() { fmt.Println(size[*smallKey, *pocket](&pocket{&smallKey{4}}), size(&pocket{})) }
