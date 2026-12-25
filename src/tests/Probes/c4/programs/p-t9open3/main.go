package main

import "fmt"

type into[K any] interface{ Into(K) K }
type Box struct{ n int }

func (b *Box) Into(k int) int { return b.n + k }
func ptr[K any, T into[K]](v T, k K) K { return v.Into(k) }

func main() { fmt.Println(ptr(&Box{7}, 1)) }
