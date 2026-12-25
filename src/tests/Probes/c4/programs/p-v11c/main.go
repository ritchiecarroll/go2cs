package main

import "fmt"

type T struct{ v int; k *T }

func (p *T) Set(v int) { p.v = v }
func (p *T) M() { f := (*p).Set; f(3) }

func main() { var t T; t.M(); fmt.Println(t.v) }
