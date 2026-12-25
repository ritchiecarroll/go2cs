package main

type t struct{}

func (t) M(v interface{ F() int }) {}

type I interface{ M(interface{ F() int }) }

func main() { var i I = t{}; println(i != nil) }
