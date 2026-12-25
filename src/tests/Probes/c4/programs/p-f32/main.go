package main

import "fmt"

type sf chan struct{ a [3]int }

func main() {
	c := make(sf, 1)
	c <- struct{ a [3]int }{[3]int{1, 2, 3}}
	fmt.Println(<-c)
	close(c)
	fmt.Println(<-c)
}
