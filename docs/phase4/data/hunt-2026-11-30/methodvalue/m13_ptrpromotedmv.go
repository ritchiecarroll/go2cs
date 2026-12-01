package main

import "fmt"

type C struct{ n int }

func (c C) Get() int { return c.n }

type V struct{ C }

func main() {
	pv := &V{C{1}}
	f := pv.Get
	pv.n = 9
	fmt.Println(f())
}
