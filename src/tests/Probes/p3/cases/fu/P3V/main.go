package main

import "fmt"

type Kind uint8
type Word uint
type Wide uint64
type Name string

const word Word = 3
const wide Wide = 3

func same[T comparable](a, b T) bool { return a == b }
func pick[T any](a T) T              { return a }

func item5() {
	var a uint64 = 123456789.0 * 1000
	var b int64 = 123456789.0 * 1000
	var c int = 123456789.0 * 1000
	var d uint32 = 65536.0 * 65535
	var e uint64 = 1e9 * 1000
	var f int64 = 2.5e9 * 2
	var g uint64 = 3.0 + 4
	h := uint64(123456789.0 * 1000)
	var i uint64 = 123456789 * 1000.0
	var j float64 = 123456789.0 * 1000
	var k int64 = -123456789.0 * 1000
	fmt.Println(a, b, c, d, e, f, g, h, i, j, k)
}

func item6() {
	var a float32 = ^0
	var b float64 = ^0
	var c float64 = ^5 + 1
	var d float32 = -(^0)
	var e float64 = ^0 * 2.5
	f := float64(^0)
	var g complex128 = ^0
	var h float64 = ^0xFFFFFFFF
	var i float64 = ^(1 << 40)
	var j float32 = ^(2 + 3)
	var k float64 = ^0x7FFFFFFF
	var l int64 = ^0xFFFFFFFF
	fmt.Println(a, b, c, d, e, f, g, h, i, j, k, l)
}

func item7() {
	var a Kind = (1 << 40) >> 38
	var b uint8 = (1 << 40) >> 38
	var c uint16 = (1 << 40) >> 30
	var d Kind = 1 << 40 >> 38
	var e int8 = (1 << 40) >> 38
	var f uint64 = (1 << 40) >> 38
	var g Kind = (1 << 4) >> 2
	fmt.Println(a, b, c, d, e, f, g)
}

const c8 = word * 5000000000
const c8w = wide * 5000000000
const c8s = word + 5000000000
const c8k = word * 5

func item8() {
	var a Word = word * 5000000000
	b := word * 5000000000
	fmt.Println(c8, c8w, c8s, c8k, a, b)
}

func item9() {
	var v string = "ab"
	var n Name = "ab"
	fmt.Println(same(v, "a"+"b"), same(v, "ab"), same(n, "a"+"b"), same("a"+"b", v))
	fmt.Println(pick("a"+"b"), pick("a"+"b"+"c"))
	fmt.Println(same(n, "ab"), same("ab", n), same("a"+"b", n), same(v, ("a" + "b")), same(v, "a"+v))
	fmt.Printf("%T\n", pick("a"+"b"))
}

func main() {
	item5()
	item6()
	item7()
	item8()
	item9()
}
