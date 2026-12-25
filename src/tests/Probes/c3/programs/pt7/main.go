package main

import "fmt"

type Option[T any] interface{ Name() string }
type Namer interface{ Name() string }
type None struct{}

func (None) Name() string { return "none" }

type Some[T any] struct{ v T }

func (s Some[T]) Name() string { return fmt.Sprint("some ", s.v) }

type someInt struct{ Some[int] }
type named struct{ Namer }

func closed[T any]() Option[T]      { return someInt{Some[int]{3}} }
func conv[T any](n Namer) Option[T] { return named{n} }

func main() { fmt.Println(closed[string]().Name(), conv[string](None{}).Name()) }
