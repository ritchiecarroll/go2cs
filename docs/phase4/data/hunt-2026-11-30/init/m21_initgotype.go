package main

import "fmt"

type box struct{ v int }

var answer = compute()

func compute() int {
	done := make(chan box)
	go func() { done <- box{42} }()
	b := <-done
	fmt.Println("init var answer", b.v)
	return b.v
}

func main() { fmt.Println("main", answer) }
