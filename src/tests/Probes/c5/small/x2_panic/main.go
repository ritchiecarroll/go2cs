package main

import (
	"fmt"
	"time"
)

func work(c chan int) {
	v := <-c
	panic(fmt.Sprint("bad ", v))
}

func main() {
	c := make(chan int)
	go work(c)
	c <- 7
	time.Sleep(time.Second)
	fmt.Println("not reached")
}
