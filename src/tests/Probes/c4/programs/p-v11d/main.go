package main

import "fmt"

type T struct{ v int }

var kept *T

func (p *T) Keep(v int) { kept = p; p.v = v }
func (p *T) M() { (*p).Keep(3) }

func main() { var t T; t.M(); fmt.Println(t.v, kept == &t) }
