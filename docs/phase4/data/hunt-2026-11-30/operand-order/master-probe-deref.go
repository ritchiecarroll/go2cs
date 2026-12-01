package main

import "fmt"

var x = 1

type T struct{ n int }

var gt T

func f(n int, done chan int) { done <- n }

func main() {
	p := &x
	q := &gt
	done := make(chan int)
	go f(*&x, done)
	x = 5
	go f((&gt).n, done)
	gt.n = 7
	fmt.Println(<-done+<-done, *p, q.n)
}
