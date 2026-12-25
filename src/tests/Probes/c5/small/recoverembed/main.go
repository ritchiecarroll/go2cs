package main

import "fmt"

type recoverer interface{ Recover() }
type rec struct{}

func (rec) Recover() { fmt.Println("got", recover()) }

type wrap struct{ recoverer }

func f()    { w := wrap{rec{}}; defer w.Recover(); panic("x") }
func main() { f(); fmt.Println("after") }
