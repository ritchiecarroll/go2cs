package main

import "fmt"

type lener interface{ Len() int }
type three struct{}

func (three) Len() int { return 3 }

type wrapped struct{ lener }

func size[T lener](v T) int { return v.Len() }

func main() { fmt.Println(size(&wrapped{three{}})) }
