package main

import "fmt"

type T struct{ name string }

func (t T) val(c chan string) { c <- t.name }

func run() {
	c := make(chan string, 2)
	t := T{"a"}
	go t.val(c)
	defer func() { fmt.Println("deferred", <-c) }()
	defer t.val(c)
	g := func() string { return t.name }
	pt := &t
	pt.name = "b"
	fmt.Println(g(), <-c)
}

func main() { run() }
