package main

import "fmt"

type Rc struct{}

const cF = 2.5

func (r *Rc) m(l float64, s int) { fmt.Println(l, s) }

func main() {
	rc := &Rc{}
	defer rc.m(cF, 1)
	defer rc.m(cF*2, 2)
}
