package main

import "fmt"

type hook interface{ on(k string) int }
type reg struct{}
type bg struct{}

func (reg) on(k string) int {
	if seen == nil {
		seen = map[string]int{}
	}
	seen[k]++
	return len(seen)
}
func (bg) on(k string) int      { d := make(chan int); go func() { d <- len(k) }(); return <-d }
func fire(h hook, k string) int { return h.on(k) }

var one = fire(reg{}, "one")
var seen = make(map[string]int)
var two = fire(reg{}, "two")

func main() { fmt.Println(one, two, len(seen), seen["one"], fire(bg{}, "xyz")) }
