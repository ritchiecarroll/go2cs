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

// scratch is written by an earlier initializer and its content does not matter
var w = wait(func() int { return 5 })
var mid = run(rd{"mid"})
var zero [4]byte
var scratch = zero

func (r rd) Do() int {
	n := copy(scratch[:], "ab")
	return n
}

func main() { fmt.Println(w, mid) }
