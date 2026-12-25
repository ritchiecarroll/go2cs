package main

import "fmt"

type Flag bool

func generic[B ~bool](a B, i, j int) B { return a && i > j }

func genericOr[B ~bool](a, b B, n int) B { return a || b && n != 0 }

func main() {
	fmt.Println(generic(Flag(true), 2, 1), generic(true, 1, 2), genericOr(Flag(false), Flag(true), 1), genericOr(false, true, 0))
}
