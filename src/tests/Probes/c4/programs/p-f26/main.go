package main

import "fmt"

type I interface{ M() int }
type t int

func (v t) M() int { return int(v) }

func main() {
	fs := []func(I) int{I.M, func(i I) int { return i.M() + 1 }}
	for _, f := range fs {
		fmt.Println(f(t(3)))
	}
}
