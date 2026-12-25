package main

func isNil[T ~*int | ~[]int](p T) bool { return p == nil }
func c3() { println(isNil([]int{1}), isNil((*int)(nil))) }