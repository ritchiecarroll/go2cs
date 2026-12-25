package main

type Wrap[T any] struct{ items []T }; type A struct{ b B }; type Padding struct{ x, y int }; type B struct{ k1 Wrap[A]; k2 Wrap[A] }

func main() {}
