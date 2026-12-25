package main

type Af[T any] struct{ V T }
func back[T any](v T) Af[T] { return Af[T](struct{ V T }{v}) }
func f1() { println(back(3).V) }