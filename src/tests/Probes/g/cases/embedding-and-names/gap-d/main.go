package main

type I interface{ M() struct{ X int } }

func main() { var i I; println(i == nil) }
