package main

import "fmt"

type ArrPtr *[3]int

type lenPtr *[3]int

type PtrCon interface{ ~*[3]int }

func unionSame[P interface{ *[3]int | ArrPtr }](p P) (s int) {
	for _, v := range p {
		s += v
	}
	return
}

func viaNamed[P PtrCon](p P) (s int) {
	for i := range p {
		s += i
	}
	return
}

func nested[P interface {
	PtrCon
	comparable
}](p P) (s int) {
	for _, v := range p {
		s += v * 2
	}
	return
}

func chanUnion[C interface{ chan int | <-chan int }](c C) (s int) {
	for v := range c {
		s += v
	}
	return
}

func main() {
	d := [3]int{7, 2, 9}
	fmt.Println(unionSame(&d), unionSame(ArrPtr(&d)), viaNamed(&d), nested(&d))
	c := make(chan int, 3)
	c <- 4
	c <- 5
	close(c)
	fmt.Println(chanUnion(c))
}
