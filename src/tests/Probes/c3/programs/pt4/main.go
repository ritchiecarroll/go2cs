package main

import "fmt"

type Option[T any] interface{ Name() string }
type Namer interface{ Name() string }
type None struct{}

func (None) Name() string { return "none" }

func conv[T any](n Namer) Option[T] { return n }

func main() { fmt.Println(conv[string](None{}).Name()) }
