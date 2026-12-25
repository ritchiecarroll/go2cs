package main

import "fmt"

type error interface{ Fail() string }
type bad struct{}

func (bad) Fail() string { return "bad" }
func get() error         { return bad{} }
func main()              { fmt.Println(get().Fail()) }
