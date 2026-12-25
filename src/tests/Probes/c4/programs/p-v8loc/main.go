package main

import "fmt"

type Lookup[K, V any] interface{ Get(K) V }
type impl struct{}

func (impl) Get(k string) int { return len(k) }
func f[T any](x Lookup[string, T]) { type L Lookup[string, T]; var l L = x; fmt.Println(l.Get("abc")) }

func main() { f[int](impl{}) }
