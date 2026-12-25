package main

import "fmt"

type S struct{ a [2]int }

func main() {
	c := make(chan [3]int, 1)
	d := make(chan S)
	close(c)
	close(d)
	fmt.Println(<-c, <-d)
}
