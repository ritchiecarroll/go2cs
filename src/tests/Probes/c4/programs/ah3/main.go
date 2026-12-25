package main

import "fmt"

type I interface{ m(s string) }
type Rc struct{ n int }

func (r *Rc) k(n int)    { fmt.Println("k", n) }
func (r *Rc) m(s string) { fmt.Println("m", s) }

var rc = &Rc{1}
var i I = rc

func main() {
	rl := &Rc{2}
	_ = rl
	defer rl.m("a" + "b")
	defer func() { fmt.Println("d") }()
}
