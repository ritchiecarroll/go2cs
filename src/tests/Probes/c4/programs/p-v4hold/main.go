package main

import "fmt"

type key interface{ ID() int }
type smallKey struct{ n int }

func (s *smallKey) ID() int { return s.n }

type holder[E key] interface{ Key() E }
type pocket struct{ k *smallKey }

func (p pocket) Key() *smallKey { return p.k }

func size[E key, D holder[E]](d D) int { return d.Key().ID() }

func main() { fmt.Println(size[*smallKey](pocket{&smallKey{4}})) }
