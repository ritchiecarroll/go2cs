package main

import "fmt"

func f[C ~chan E, E any](c C) chan E { return (chan E)(c) }

func main() { c := make(chan int, 1); c <- 4; fmt.Println(<-f(c)) }
