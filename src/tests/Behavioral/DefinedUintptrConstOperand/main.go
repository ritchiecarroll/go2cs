// Regression test: a constant past int32 beside a value of a type defined over uintptr. The constant is arithmetic that C#
// computes as a `long`, and its cast to `uintptr` left C# two operators to choose from, UP's and uintptr's (CS9342).
package main

import "fmt"

type UP uintptr
type Outer UP
type U32 uint32
type U uint

const typed UP = 1<<34 - 1

func show[T any](v T) { fmt.Printf("%T %v;", v, v) }

func operators(x UP) {
	fmt.Println(x+(1<<32-1), x-(1<<32-1), x*(1<<32-1), x/(1<<32-1), x%(1<<32-1))
	fmt.Println((1<<32-1)+x, (1<<32-1)-x, (1<<32-1)*x, (1<<32-1)/x, (1<<32-1)%x)
	fmt.Println(x&(1<<32-1), x|(1<<32-1), x^(1<<32-1), x&^(1<<32-1))
	fmt.Println((1<<32-1)&x, (1<<32-1)|x, (1<<32-1)^x, (1<<32-1)&^x)
	fmt.Println(x == (1<<32-1), x != (1<<32-1), x < (1<<32-1), x <= (1<<32-1), x > (1<<32-1), x >= (1<<32-1))
	fmt.Println((1<<32-1) == x, (1<<32-1) != x, (1<<32-1) < x, (1<<32-1) <= x, (1<<32-1) > x, (1<<32-1) >= x)
	fmt.Println(x-(1<<32-1), x >= ((1<<31-1)*2), ((1<<31-1)*2)-x, x+(1<<40+1)/3, x-UP(1<<32-1), typed-x, x-(1<<63-1))
}

func assigned(x UP) UP {
	x += 1<<32 - 1
	x -= 1<<31 - 1
	x *= 1<<31 + 1
	x /= 1<<32 - 1
	x %= 1<<32 - 1
	x |= 1<<40 + 1
	x ^= 1<<33 - 1
	x &= 1<<40 - 1
	x &^= 1<<32 - 1
	return x
}

func main() {
	operators(0x6D)
	operators(1<<32 - 1)
	operators(1 << 35)
	fmt.Println(assigned(7), assigned(1<<35))

	p, o, u := uintptr(7), Outer(7), U(7)
	fmt.Println(p-(1<<32-1), o-(1<<32-1), (1<<32-1) >= o, u-(1<<32-1))

	// The value keeps its type, the one that the constant itself says included.
	show(assigned(9) - (1<<32 - 1))
	show(p - (1<<32 - 1))
	show(o - (1<<32 - 1))
	show(UP(1) + (1<<32 - 1))
	show(typed + (1<<32 - 1))
	show(U32(1) + (1<<31 - 1))
	show(U(1) + (1<<32 - 1))
	z := UP(3) - 2 + (1<<32 - 1)
	var e any = z
	fmt.Println(e == any(UP(1<<32)))
}
