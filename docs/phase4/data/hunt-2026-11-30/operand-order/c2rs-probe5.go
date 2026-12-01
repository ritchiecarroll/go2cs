package main

import "fmt"

var a = make(chan int, 1)
var b = make(chan int, 1)
var chans = []chan int{a}

func idx() int          { return 0 }
func pair() (int, int)  { chans[0] = b; return 1, 2 }
func must(x, y int) int { return x + y }

func main() {
	chans[idx()] <- must(pair())
	fmt.Println(len(a), len(b))
}
