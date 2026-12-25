package main

type I interface{ M(interface{ F() int }) error }

func main() { var i I; println(i == nil) }
