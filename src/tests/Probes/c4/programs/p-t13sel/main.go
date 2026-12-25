package main

import "fmt"

func f[C ~chan E, E any](c C) E {
	select {
	case v := <-c:
		return v
	}
}

func main() { c := make(chan int, 1); c <- 4; fmt.Println(f(c)) }
