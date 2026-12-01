package main

import "fmt"

func Reply[T any](req chan chan T, v T) {
	r := <-req
	r <- v
}

func First[T any](a, b <-chan T) (T, string) {
	select {
	case v := <-a:
		return v, "a"
	case v := <-b:
		return v, "b"
	}
}

func main() {
	req := make(chan chan string)
	go Reply(req, "pong")
	r := make(chan string)
	req <- r
	fmt.Println(<-r)
	a := make(chan int, 1)
	b := make(chan int)
	a <- 5
	fmt.Println(First(a, b))
	close(b)
	v, from := First(make(chan int), b)
	fmt.Println(v, from)
}
