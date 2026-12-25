package main

import "fmt"

type named func(int) int

func double(n int) int { return n * 2 }

func main() {
	f := (func(int) int)(double)
	fmt.Println(f(8), named(double)(7), (named)(double)(1))
}
