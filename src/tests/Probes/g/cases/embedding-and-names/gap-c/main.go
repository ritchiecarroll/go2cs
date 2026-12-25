package main

type I interface{ M(func(struct{ X int }) error) }

func main() { var i I; println(i == nil) }
