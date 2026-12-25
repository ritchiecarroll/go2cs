package main

import (
	"fmt"

	"example.com/gpath/lib2"
)

type Z1 lib2.X1

type Z2 lib2.X2

type Z3 lib2.X3

type Z4 lib2.X4

type Z5 lib2.X5

type Z6 lib2.X6

type Z7 lib2.X7

type Z8 lib2.X8

type Z9 lib2.X9

type Z10 lib2.X10

type Z11 lib2.X11

type Z12 lib2.X12

type Z13 lib2.X13

type Z14 lib2.X14

func main() {
	var z1 Z1
	fmt.Printf("%T\n", z1)
	var z2 Z2
	fmt.Printf("%T\n", z2)
	var z3 Z3
	fmt.Printf("%T\n", z3)
	var z4 Z4
	fmt.Printf("%T\n", z4)
	var z5 Z5
	fmt.Printf("%T\n", z5)
	var z6 Z6
	fmt.Printf("%T\n", z6)
	var z7 Z7
	fmt.Printf("%T\n", z7)
	var z8 Z8
	fmt.Printf("%T\n", z8)
	var z9 Z9
	fmt.Printf("%T\n", z9)
	var z10 Z10
	fmt.Printf("%T\n", z10)
	var z11 Z11
	fmt.Printf("%T\n", z11)
	var z12 Z12
	fmt.Printf("%T\n", z12)
	var z13 Z13
	fmt.Printf("%T\n", z13)
	var z14 Z14
	fmt.Printf("%T\n", z14)
	fmt.Println(2, z2.First(), z2.Second())
	fmt.Println(5, z5.First(), z5.Second())
	fmt.Println(8, z8.First(), z8.Second())
	fmt.Println(9, z9.First(), z9.Second())
	fmt.Println(10, z10.First(), z10.Second())
	fmt.Println(11, z11.First(), z11.Second())
	fmt.Println(13, z13.First(), z13.Second())
}
