package main

import "fmt"

type C struct{ n int }

func (c C) Get() int { return c.n }

type W struct{ *C }

func main() {
	w := W{&C{1}}
	f := w.Get
	w.n = 9
	fmt.Println(f())
}
