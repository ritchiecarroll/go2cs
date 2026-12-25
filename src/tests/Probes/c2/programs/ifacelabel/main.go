package main

import "fmt"

type Value interface{ Num() float64 }

type number float64

func (n number) Num() float64 { return float64(n) }

var zero Value = number(0)

func name(n number) string {
	switch n {
	case zero:
		return "zero"
	}
	return "other"
}

func main() { fmt.Println(name(0), name(1)) }
