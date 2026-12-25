package main

import "fmt"

type Rc struct{}
type Lv int
type Nm string

const cI = 5
const cF = 2.5

func (r *Rc) m(l Lv, s Nm) { fmt.Println(l, s) }

func main() {
	rc := &Rc{}
	defer rc.m(cI, "s")
	defer rc.m(cI*2, "s")
}
