package main

import "fmt"

type Option[T any] interface{ Name() string }
type Some[T any] struct{ v T }

func (s Some[T]) Name() string { return fmt.Sprint("some ", s.v) }

func closed[T any]() Option[T] { return Some[int]{3} }

func main() { fmt.Println(closed[string]().Name()) }
