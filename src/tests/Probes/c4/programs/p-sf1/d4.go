package main

func fd4[C ~chan E, E any](c C) chan E { return (chan E)(c) }
func d4() { println(cap(fd4(make(chan int, 3)))) }