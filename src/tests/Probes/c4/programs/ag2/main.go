package main

import "fmt"

const cS, cF = "c", 1.5

type I42 interface{ m42(a float64, s string) }
type Rc struct{ n int }

func (r *Rc) m116(n int)              { fmt.Println("m116", n) }
func (r *Rc) m42(a float64, s string) { fmt.Println("m42", a, s) }

func main() {
	rc := &Rc{1}
	var i I42 = rc
	defer i.m42(cF, "x")
	defer i.m42(2, cS)
	defer rc.m116(3)
	defer (*Rc).m116(rc, 4)
	defer func() { fmt.Println("d") }()
}
