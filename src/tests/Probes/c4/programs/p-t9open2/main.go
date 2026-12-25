package main

import "fmt"

type into[K any] interface{ Into(K) K }
type Many []int

func (m Many) Into(k []int) []int { return append(k, m...) }
func nested[K any, T into[[]K]](v T, k []K) []K { return v.Into(k) }

func main() { fmt.Println(nested(Many{2}, []int{1})) }
