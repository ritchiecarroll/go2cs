package main

import "fmt"

type Cancel func()

func c1()          { fmt.Println("c1") }
func c2()          { fmt.Println("c2") }
func r1() int      { fmt.Println("r1"); return 1 }
func r2() int      { fmt.Println("r2"); return 2 }
func v1(xs ...int) { fmt.Println("v1", xs) }
func v2(xs ...int) { fmt.Println("v2", xs) }

func params(c Cancel, r func() int, v func(...int), p func()) {
	defer c()
	defer r()
	defer v()
	defer p()
	c, r, v, p = c2, r2, v2, c2
}

func literalRead() {
	r := r1
	show := func() { r() }
	defer r()
	r = r2
	show()
}

func main() {
	params(c1, r1, v1, c1)
	literalRead()
}
