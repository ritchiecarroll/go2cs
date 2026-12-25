package main

type Option[T any] interface{ Name() string }
type Some[T any] struct{ v T }
func (Some[T]) Name() string { return "some" }
