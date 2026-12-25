package main

import "fmt"

type d struct{ n int }
type P *d

func split(in *d, out chan int) { out <- in.n }

func main() {
	var u P = &d{4}
	c := make(chan int)
	go split(u, c)
	fmt.Println(<-c)
	defer func(p *d, s string) { fmt.Println(p.n, s) }(u, "deferred")
	split2(u)
}
func split2(in *d) { fmt.Println(in.n) }
