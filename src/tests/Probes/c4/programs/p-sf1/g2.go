package main

type refG struct{ n int }
func (p *refG) Set(n int) { p.n = n }
func (p *refG) via() { f := (*p).Set; f(5) }
func g2() { r := &refG{}; r.via(); println(r.n) }