package main

import "fmt"

func try(name string, f func()) {
	defer func() { fmt.Println(name, "->", recover()) }()
	f()
}

func main() {
	try("close nil", func() {
		var c chan int
		close(c)
	})
	try("close closed", func() {
		c := make(chan int)
		close(c)
		close(c)
	})
	try("send closed", func() {
		c := make(chan int, 1)
		close(c)
		c <- 1
	})
	try("recv closed", func() {
		c := make(chan int, 1)
		c <- 5
		close(c)
		v, ok := <-c
		w, ok2 := <-c
		fmt.Println(v, ok, w, ok2)
	})
	try("nil select", func() {
		var c chan int
		select {
		case v := <-c:
			fmt.Println(v)
		default:
			fmt.Println("default")
		}
	})
}
