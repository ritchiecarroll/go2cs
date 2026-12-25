package main

import "fmt"

type base struct{ n int }

func (b *base) Len() int { return b.n }

type lener interface{ Len() int }
type wrapped struct{ *base }
type deep struct{ wrapped }

func size[T lener](v T) int { return v.Len() }

func main() { fmt.Println(size(&wrapped{&base{4}}), size(&deep{wrapped{&base{5}}})) }
