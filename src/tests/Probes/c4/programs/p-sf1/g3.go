package main

func fg3[A ~[2]T, T any](a, b T) A { return A{a, b} }
func g3() { println(fg3[[2]int](1, 2)[1]) }