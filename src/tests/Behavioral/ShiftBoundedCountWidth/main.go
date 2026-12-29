package main

import "fmt"

// An untyped constant shifted by a count that is not constant takes the type its context gives the
// shift: int here, unless the context says otherwise. A count a mask or a modulo bounds below the
// width needs no guard, and the shift still runs at that type's width.

type Level int
type Flags uint

const one = 1
const three = 3

var counts = []int{0, 1, 7, 30, 31, 32, 40, 62, 63}

func shortVar(n int) int {
	x := 1 << (n & 63)
	return x
}

func declared(n int) int {
	var y int = 1 << (n & 63)
	return y
}

func maskOf(n int) int {
	mask := 1<<(n&63) - 1
	return mask
}

func element(n int) int {
	s := make([]int, 1)
	s[0] = 1 << (n & 63)
	return s[0]
}

func boxed(n int) any {
	return any(1 << (n & 63))
}

func compared(n int, x int) bool {
	if 1<<(n&63) == x {
		return true
	}

	return false
}

func opAssign(n int) int {
	x := 0
	x |= 1 << (n & 63)
	x += 1 << (n & 63)
	return x
}

func take(v int) int { return v }

func argument(n int) int {
	return take(1 << (n & 63))
}

func returned(n int) int {
	return 1 << (n & 63)
}

func id[T any](v T) T { return v }

func generic(n int) any {
	return id(1 << (n & 63))
}

func indexed(n int) int {
	table := [16]int{0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 150}
	return table[1<<(n&3)]
}

func asUint(n int) uint {
	var u uint = 1 << (n & 63)
	return u
}

func asUintptr(n int) uintptr {
	var p uintptr = 1 << (n & 63)
	return p
}

func asLevel(n int) Level {
	var l Level = 1 << (n & 63)
	return l
}

func asFlags(n int) Flags {
	var f Flags = 1 << (n & 63)
	return f
}

func asInt64(n int) int64 {
	var z int64 = 1 << (n & 63)
	return z
}

func asInt32(n int) int32 {
	var z int32 = 1 << (n & 31)
	return z
}

func namedConstant(n int) (int, int) {
	a := one << (n & 63)
	b := three << (n & 62)
	return a, b
}

func negative(n int) (int, int) {
	a := -1 << (n & 63)
	b := -3 << (n & 62)
	return a, b
}

func otherLiterals(n int) (int, int, int) {
	a := 3 << (n & 62)
	b := 0x7fffffff << (n & 31)
	c := 'a' << (n & 31)
	return a, b, int(c)
}

func maskOnTheLeft(n int) int {
	return 1 << (63 & n)
}

func modulo(u uint) int {
	return 1 << (u % 64)
}

func smallMask(n int) (int, int, int) {
	a := 1 << (n & 7)
	b := 1 << (n & 30)
	c := 1 << (n & 31)
	return a, b, c
}

func rightShift(n int) (int, int, int) {
	a := 1000 >> (n & 63)
	b := -1000 >> (n & 63)
	c := 1000 >> (n & 31)
	return a, b, c
}

func literalArithmetic(n int) int {
	return (4 - 1) << (n & 62)
}

func typedReceiver(n int) uint64 {
	return uint64(1) << (n & 63)
}

func unmasked(n int) int {
	return 1 << n
}

type pair struct {
	low  int
	high int
}

func inLiteral(n int) ([]int, pair) {
	return []int{1 << (n & 63), 1 << (n & 3)}, pair{low: 1 << (n & 7), high: 1 << (n & 63)}
}

func besideTyped(n int, base int) int {
	return base + 1<<(n&63)
}

// A shift whose count keeps it within 32 bits: arithmetic on it is int arithmetic all the same, and leaves them.
func smallArithmetic(n int) (int, int, int, int) {
	a := (1 << (n & 15)) * 1000000
	b := 1<<(n&30) + 1<<(n&30)
	c := (1<<(n&15) - 1) * 65536 * 4
	d := -(1 << (n & 30)) * 3
	return a, b, c, d
}

func smallShifted(n int) (int, int, int) {
	a := 1 << (n & 15) << (n & 31)
	b := (1000000 >> (n & 3)) * (1 << (n & 15))
	c := ^(1 << (n & 15)) * 1000000
	return a, b, c
}

// A shift by a count nothing bounds, of a shift by one a mask does.
func smallShiftedFurther(n int, m uint) (int, int, any, any) {
	return (1 << (n & 7)) << m, ((1 << (n & 7)) + 1) << m, -(1 << (n & 7)) << m, (1000 << (n & 7)) >> m
}

func smallOperand(n int, base int) (int, int, bool) {
	total := 3 * (1 << (n & 30))
	total += (1 << (n & 30)) * 2
	return total, base * (1 << (n & 30)) * 4, (1<<(n&15))*1000000 > 1<<31
}

func smallElement(n int) ([]int, pair, int) {
	table := make([]int, 6)
	table[(1<<(n&2))+1] = (1 << (n & 30)) * 5
	return table, pair{low: (1 << (n & 15)) * 1000000, high: 7 * (1 << (n & 30)) / 7}, take((1 << (n & 15)) * 1000000)
}

// And where the value's own type is taken, it is an int.
func smallBoxed(n int) (any, any, any) {
	var a any = 1 << (n & 7)
	b := []any{1 << (n & 7), 1000 >> (n & 31)}
	return a, b[1], map[any]any{1 << (n & 3): -(1 << (n & 7))}[1<<(n&3)]
}

func smallAsserted(n int) (int, bool, bool) {
	var a any = 1 << (n & 7)
	v, ok := a.(int)
	return v, ok, a == 1<<(n&7)
}

func smallGeneric(n int) (any, any) {
	return id(1 << (n & 7)), any(max(1<<(n&3), 5))
}

func genericCount[N int | uint](n N) int {
	return 1 << (n & 63)
}

func genericResult[T int | int64](n int) T {
	return 1 << (n & 63)
}

// parenthesized shifts one constant in parentheses, which mean nothing to Go.
func parenthesized(n int) (int, int, int, int64, uint64, uint8, any) {
	return (-5) << (n & 63), (three)<<(n&31) + 1, (5) << n, (-three) << (n & 31), (5) << (n & 63), (5) << (n & 3), (^5) << (n & 7)
}

func main() {
	for _, n := range counts {
		fmt.Println("count", n)
		fmt.Println(shortVar(n), declared(n), maskOf(n), element(n))
		b := boxed(n)
		fmt.Printf("%v %T\n", b, b)
		fmt.Println(compared(n, 1<<31), compared(n, 1<<40), compared(n, 1))
		fmt.Println(opAssign(n), argument(n), returned(n))
		g := generic(n)
		fmt.Printf("%v %T\n", g, g)
		fmt.Println(indexed(n))
		fmt.Println(asUint(n), asUintptr(n), asLevel(n), asFlags(n), asInt64(n), asInt32(n))
		fmt.Println(namedConstant(n))
		fmt.Println(negative(n))
		fmt.Println(otherLiterals(n))
		fmt.Println(maskOnTheLeft(n), modulo(uint(n)), modulo(uint(n)+64))
		fmt.Println(smallMask(n))
		fmt.Println(rightShift(n))
		fmt.Println(literalArithmetic(n), typedReceiver(n), unmasked(n))
		fmt.Println(inLiteral(n))
		fmt.Println(smallArithmetic(n))
		fmt.Println(smallShifted(n))
		fmt.Println(smallShiftedFurther(n, uint(n)))
		fmt.Println(smallOperand(n, 3))
		fmt.Println(smallElement(n))
		c, d, e := smallBoxed(n)
		fmt.Printf("%v %T %v %T %v %T\n", c, c, d, d, e, e)
		fmt.Println(smallAsserted(n))
		h, i := smallGeneric(n)
		fmt.Printf("%v %T %v %T\n", h, h, i, i)
		fmt.Println(besideTyped(n, 5), genericCount(n), genericCount(uint(n)), genericResult[int](n), genericResult[int64](n))
		p, q, r, s, t, u, v := parenthesized(n)
		fmt.Printf("%v %v %v %v %v %v %v %T\n", p, q, r, s, t, u, v, v)
	}
}
