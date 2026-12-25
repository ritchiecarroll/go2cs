package main

import "fmt"

type S struct {
	fs []func(args ...int)
	m  map[string]func(...string)
}
type C chan func(args ...int)

func main() {
	s := S{m: map[string]func(...string){}}
	s.fs = append(s.fs, func(args ...int) { fmt.Println(len(args)) })
	s.fs[0](1, 2, 3)
	s.m["a"] = func(x ...string) { fmt.Println(x) }
	s.m["a"]("q", "r")
	c := make(C, 1)
	c <- s.fs[0]
	(<-c)(1)
}
