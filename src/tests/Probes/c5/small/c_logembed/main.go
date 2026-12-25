package main

import "fmt"

type Logger interface{ Logf(f string, a ...any) }
type out struct{}

func (out) Logf(f string, a ...any) { fmt.Printf(f+"\n", a...) }

type base struct{ Logger }
type srv struct{ base }

func main() { s := srv{base{out{}}}; s.Logf("a %d", 1) }
