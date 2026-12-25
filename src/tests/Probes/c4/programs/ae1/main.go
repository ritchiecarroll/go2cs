package main

import "fmt"

func main() {
	fs := append([]func(ss ...string) int{func(ss ...string) int { panic("no") }}, func(ss ...string) int { return len(ss) })
	fmt.Println(len(fs), fs[1]("a", "b"))
}
