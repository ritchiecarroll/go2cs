package main

import "fmt"

type Sink interface {
	Put(v struct{ A int }) string
}

type sink struct{}

func (sink) Put(v struct{ A int }) string { return fmt.Sprint("put ", v.A) }

var Last struct{ A int }

func local() struct{ A int } {
	v := struct{ A int }{3}
	return v
}

func main() {
	var s Sink = sink{}
	x := struct{ A int }{1}
	fmt.Println(s.Put(x), s.Put(local()))
	Last = x
	fmt.Println(s.Put(Last), Last == x)
}
