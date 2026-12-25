package main

import "fmt"

type namer interface{ Name() string }
type both interface{ namer }
type P struct{}

func (p *P) Name() string { return fmt.Sprint(p == nil) }
func zero[T both]() namer { var z T; return z }

func main() { fmt.Println(zero[*P]() == nil, zero[*P]().Name()) }
