package main

func fd3[C ~chan E, E any](c C, e E) { select { case c <- e: default: } }
func d3() { c := make(chan int, 1); fd3(c, 1); println(<-c) }