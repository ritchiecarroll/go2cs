package main

import "fmt"

type Kind uint8

type Port uint16

type Mode uint32

// A constant expression whose step is wider than its result: Go computes the step exactly and the result fits
// the defined type.

func declared() {
	var a Kind = (1 << 40) >> 38
	var b Kind = 1 << 40 >> 38
	var c Port = (1 << 40) >> 30
	var d Mode = (1 << 40) / 1024
	var e Kind = (1<<40 - 1) & 0xF0

	fmt.Println(a, b, c, d, e)
	fmt.Printf("%T %T %T %T %T\n", a, b, c, d, e)
}

func converted() {
	a := Kind((1 << 40) >> 38)
	b := Port((1 << 34) >> 20)

	fmt.Println(a, b)
	fmt.Printf("%T %T\n", a, b)
}

func show(k Kind, p Port) string {
	return fmt.Sprint(k, p)
}

func plain() {
	var a uint8 = (1 << 40) >> 38
	var b uint16 = (1 << 40) >> 30
	var c int8 = (1 << 40) >> 38
	var d uint64 = (1 << 40) >> 38

	fmt.Println(a, b, c, d)
}

func small() {
	var a Kind = (1 << 4) >> 2
	var b Port = 1<<10 + 3
	var c Mode = 0644 | 1<<9

	fmt.Println(a, b, c)
}

func main() {
	declared()
	converted()
	fmt.Println(show((1<<40)>>38, (1<<40)>>30))
	plain()
	small()
}
