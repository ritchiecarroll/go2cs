package main

import "fmt"

// zeebo/xxh3 declares `type ui = uintptr` and aligns with `ui(l) &^ 15` (hash64.go:90). An alias names the SAME type
// as uintptr, so every form here must convert exactly as its uintptr spelling does.
type ui = uintptr

type ni = int

type nu = uint

type u64 = uint64

// A NAMED type over a native or 64-bit unsigned type takes the same bare-literal complement in its own width.
type np uintptr

type nw uint

type n64 uint64

// A named 32-bit type beside a constant whose own arithmetic leaves int32 on the way.
type h32 uint32

type s32 int32

const shift = 4

func top(l int) ui { return ui(l) &^ 15 }

func topNamed(l int) np { return np(l) &^ 15 }

// The mask in parentheses and as arithmetic of literals, `x &^ (1<<3 - 1)`.
func masks(w u64, y n64, x nw, p ui) {
	fmt.Println(w&^(7), w&^(1<<3-1), w&^(8|1), w&^(1<<40-1), max(w, w&^(1<<3-1)))
	fmt.Println(y&^(7), y&^(1<<3-1), y&^(1<<shift-1), y&^(1<<shift))
	fmt.Println(x&^(7), x&^(1<<3-1), x&^(1<<40-1), y&^(1<<40-1), p&^(1<<40-1), p&^(1<<3-1))
	w &^= 1<<3 - 1
	fmt.Println(w)
}

func named32(h h32, s s32) {
	fmt.Println(h+(1<<31-1), h-(1<<31-1), h*(1<<31-3), s-(1<<31-1), s+(1<<31-1), -s-(1<<31-2))
	h -= 1<<31 - 1
	s -= 1<<31 - 1
	hs := []s32{s, 1<<31 - 1, -(1<<31 - 1)}
	fmt.Println(h, s, hs, h == 1<<31-1, any(s-(1<<31-1)) == any(s32(1)))
}

func main() {
	masks(1003, 1003, 1003, 1003)
	named32(7, -9)

	fmt.Println(top(37), top(16), top(0))

	var a ui = 1000
	a &^= 7
	fmt.Println(a)

	b := ui(0xFFFF)
	fmt.Println(b&^(1<<shift-1), b&(1<<shift-1), b|1<<shift)

	var n ni = -37
	fmt.Println(n&^15, n&^-16)

	var u nu = 0xABCD
	fmt.Println(u&^0xFF, u&^(1<<shift-1))

	var w u64 = ^u64(0)
	fmt.Println(w&^1, w&^(1<<63))
	w &^= 0xF0
	fmt.Println(w)

	fmt.Println(topNamed(37), topNamed(16))

	x := nw(0xABCD)
	fmt.Println(x&^0xFF, x&^1)

	y := ^n64(0)
	fmt.Println(y&^1, y&^0xFFFF)
}
