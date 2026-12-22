package main

import "fmt"

type count int
type mask uint

const low = -4

// A negative constant to the left of a bitwise operator is cast to the other operand's type.
func main() {
	i, n, m := 6, count(9), mask(12)
	var u uint = 5
	var p uintptr = 7

	fmt.Println(-2|i, -1&i, -4^i, -2&^i, i|-2, i&^-2)
	fmt.Println(-8+i, -3%i, -9*i, -7/i, -2 < i, -i|1)
	fmt.Println(-2|n, -1&n, -4^n, -8-n, n|-2)
	fmt.Println(+3|i, +3&u, 3|p, ^0&i, -(2+1)|i, -1<<2|i, (-2)|i, low|i, low|n)
	fmt.Println(int64(-2)|int64(i), int8(-3)|int8(i), int32(-3)&int32(i))
	fmt.Println(m&^1, ^mask(0)&m, 0xF0|m)

	x := -2 | i
	x |= -8
	x = -16 | x&7
	fmt.Println(x, -1^(-1&i), -1^-i)
	fmt.Println([]int{-2 | i, -4 & i}[1], func() int { return -2 | i }())

	switch -2 | i {
	case -2:
		fmt.Println("minus two")
	}

	if -1&i == 6 && -1&i != -2|i {
		fmt.Println("equal")
	}

	// A string conversion of a constant that is no code point.
	var text any = string(rune(-1))
	fmt.Println(string(low) == "\ufffd", string(-1) == text)
}
