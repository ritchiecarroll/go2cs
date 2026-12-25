package main

import (
	"fmt"
	"iter"
	"runtime"
	"sync"
)

func rows() iter.Seq[int] {
	return func(yield func(int) bool) {
		done := false
		defer func() {
			if done {
				fmt.Print(" commit")
			} else {
				fmt.Print(" rollback")
			}
		}()
		for i := range 3 {
			if !yield(i) {
				break
			}
		}
		done = true
	}
}

var c = make(chan int, 99)

func plain() {
	defer func() { fmt.Println(" |", recover()) }()
	fmt.Print("plain:")
	for range rows() {
		panic("p")
	}
}
func receive() {
	defer func() { fmt.Println(" |", recover()) }()
	fmt.Print("receive:")
	for range rows() {
		<-c
		panic("p")
	}
}
func deferred() {
	defer func() { fmt.Println(" |", recover()) }()
	fmt.Print("defer in body:")
	for range rows() {
		defer fmt.Print(" body's")
		panic("p")
	}
}
func body(i int) {
	<-c
	panic("p")
}
func named() {
	defer func() { fmt.Println(" |", recover()) }()
	fmt.Print("body in a function:")
	for i := range rows() {
		body(i)
	}
}
func literal() {
	defer func() { fmt.Println(" |", recover()) }()
	fmt.Print("body in a literal:")
	for i := range rows() {
		func() {
			<-c
			panic(i)
		}()
	}
}
func direct() {
	defer func() { fmt.Println(" |", recover()) }()
	fmt.Print("direct call:")
	rows()(func(i int) bool {
		<-c
		panic("p")
	})
}
func exit() {
	var wg sync.WaitGroup
	wg.Add(1)
	fmt.Print("Goexit:")
	go func() {
		defer wg.Done()
		for range rows() {
			<-c
			runtime.Goexit()
		}
	}()
	wg.Wait()
	fmt.Println()
}
func breaks() {
	fmt.Print("break:")
	for range rows() {
		<-c
		break
	}
	fmt.Println()
}

func main() {
	for range 99 {
		c <- 1
	}
	plain()
	receive()
	deferred()
	named()
	literal()
	direct()
	breaks()
	exit()
}
