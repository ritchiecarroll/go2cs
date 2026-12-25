package main

import "fmt"

const ptrBits = 64

func set(dst *uintptr, j, src uintptr) {
	const bits uintptr = 5
	*dst = (*dst)&^(((1<<(min(bits, ptrBits)))-1)<<j) | (src << j)
}

func main() {
	var dst uintptr = 0xffff
	set(&dst, 2, 3)
	fmt.Println(dst)
	var j uintptr = 4
	const c uintptr = 3
	var x uintptr = 0xffff &^ (((1 << c) - 1) << j)
	fmt.Println(x)
}
