package main

import (
	"fmt"
	"time"
)

type A int

func (a A) String() string { return fmt.Sprintf("A(%d)", int(a)) }

type F float64
type C complex128
type P uintptr

const k P = 9

type num interface {
	~int | ~float64 | ~uint8 | ~complex128
}

func plus[T num](x T) T { return +x }

func kind(x any) string { return fmt.Sprintf("%T", x) }

func main() {
	var a A = 1
	var f F = 1.5
	var c C = 1 + 2i
	var p P = +5
	d := 2 * time.Second

	// Go's +x is x with x's type: a value stored in an interface keeps its methods.
	fmt.Println(+a, +f, +c, +p, +d, +k)
	fmt.Println(kind(+a), kind(+f), kind(+c), kind(+p), kind(+d), kind(+k))
	x, y := +a, +d
	fmt.Println(x, y, x == a, y == d)
	if _, ok := any(+a).(fmt.Stringer); !ok {
		fmt.Println("+a lost its String method")
	}
	fmt.Println(map[any]string{A(1): "found"}[+a], []any{+a, +f})

	// The predeclared types, those C# widens or has no unary plus for among them.
	var u8 uint8 = 200
	var i8 int8 = -128
	var u uintptr = 3
	var c128 complex128 = 2i
	var c64 complex64 = 1
	fmt.Println(+u8, +i8, +u, +c128, +c64)
	fmt.Println(kind(+u8), kind(+i8), kind(+u), kind(+c128), kind(+c64))
	fmt.Println(kind(+5), kind(+1.5), kind(+'a'), kind(+2i))

	// A type parameter, and signs over signs.
	fmt.Println(plus(3), plus(a), plus(u8), plus(f), plus(c))
	fmt.Println(-(+a), +(-a), - -a, -(+p) == -p, +a + +a)
}
