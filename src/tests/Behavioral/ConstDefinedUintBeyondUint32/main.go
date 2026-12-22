package main

import "fmt"

type Word uint

type Wide uint64

type Addr uintptr

const word Word = 3

const wide Wide = 3

const addr Addr = 3

// A constant of a defined type over uint whose value is past uint32 and within int64.

const product = word * 5000000000

const sum = word + 5000000000

const shifted = word << 33

const converted = Word(1 << 40)

const small = word * 5

const top = ^Word(0)

const half = ^Word(0) >> 1

const wideProduct = wide * 5000000000

const addrProduct = addr * 5000000000

func main() {
	fmt.Println(product, sum, shifted, converted, small, top, half)
	fmt.Printf("%T %T %T %T\n", product, shifted, converted, top)
	fmt.Println(wideProduct, addrProduct)
	fmt.Printf("%T %T\n", wideProduct, addrProduct)

	var a Word = word * 5000000000
	b := word * 5000000000

	fmt.Println(a, b, a == product, b+1)
}
