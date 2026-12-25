package main

import "fmt"

type done chan struct{}

func work(c done) { defer close(c) }

func main() {
	c, d := make(done), make(done)
	work(c)
	go close(d)
	<-c
	<-d
	fmt.Println("closed")
}
