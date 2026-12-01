package main

import (
	"fmt"
	"sync"
	"time"
)

var base = 3

// time.AfterFunc starts the goroutine; nothing before it is relocated
var timed = after()

func after() int {
	c := make(chan int, 1)
	time.AfterFunc(0, func() { c <- base + 3 })
	return <-c
}

// a goroutine reached through a function value (the disclosed form)
var viaValue = run(work)

func work(c chan int) { c <- base + 4 }

func run(f func(chan int)) int {
	c := make(chan int)
	go f(c)
	return <-c
}

// sync.OnceValue and a WaitGroup after it
var once = sync.OnceValue(func() int { return base })

func main() {
	fmt.Println(timed, viaValue, once())
}
