package main

type Namer interface{ Name() string }
func fb2[T any](n Namer) Option[T] { return n }
func b2() { println(fb2[string](Some[int]{3}).Name()) }