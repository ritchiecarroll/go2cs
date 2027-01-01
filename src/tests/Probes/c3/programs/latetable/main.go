package main

import "fmt"

type Doer interface{ Do() int }

func wait(f func() int) int {
	d := make(chan int)
	go func() { d <- f() }()
	return <-d
}
func run(d Doer) int { return d.Do() }

type rd struct{ name string }

// no goroutine in the program's own text of the initializer, a plain go statement elsewhere
var started = make(chan int, 1)
var w = start()
var mid = run(rd{"mid"})
var table [256]byte
var lower = table

func start() int { go func() { started <- 1 }(); return 1 }

func (r rd) Do() int { return int(lower['x']) + len(lower) }

func main() { fmt.Println(<-started, w, mid) }
