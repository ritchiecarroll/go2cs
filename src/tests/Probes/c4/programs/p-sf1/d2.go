package main

func fd2[C ~chan E, E any](in chan E) C { return in }
func d2() { println(cap(fd2[chan int](make(chan int, 2)))) }