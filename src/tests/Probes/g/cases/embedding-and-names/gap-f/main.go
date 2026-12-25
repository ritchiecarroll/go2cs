package main

import "gap/lib"

type t struct{}

func (t) M(v struct{ X int }) { println(v.X) }

func main() { var i lib.I = t{}; i.M(struct{ X int }{1}) }
