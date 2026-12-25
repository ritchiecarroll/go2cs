package main

import "fmt"

type C chan int

func main() {
	c := C(make(chan int))
	var d chan int = c
	fmt.Println(c == d, d != c, C(nil) == d)
}
