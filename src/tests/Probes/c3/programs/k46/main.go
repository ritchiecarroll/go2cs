package main

import (
	"fmt"
	"time"
)

type A int

func (a A) String() string { return fmt.Sprintf("A(%d)", int(a)) }

type F float64
type S string

func kind(x any) string { return fmt.Sprintf("%T", x) }

func show[T any](x T) string { return fmt.Sprintf("%T", x) }

func main() {
	var a A = 1
	var f F = 1.5
	var u8 uint8 = 200
	var i8 int8 = -128
	var u16 uint16 = 65535
	d := time.Second
	fmt.Println(kind(+a), kind(-a), kind(^a), kind(a+0), kind(a<<1), kind(+f), kind(-f), kind(+d), kind(-d))
	fmt.Println(+a, -a, ^a, a+1, -d)
	fmt.Println(kind(+u8), kind(-u8), kind(^u8), kind(+i8), kind(-i8), kind(^u16), kind(+u16))
	fmt.Println(+u8, -u8, ^u8, +i8, -i8, ^u16, -u16)
	x := +a
	y := +u8
	z := -u16
	fmt.Println(kind(x), kind(y), kind(z), show(+a), show(+u8), show(-u8))
	switch v := any(+a).(type) {
	case A:
		fmt.Println("A", v)
	default:
		fmt.Printf("other %T\n", v)
	}
	r := 'a'
	fmt.Println(kind(+r), kind(-r), kind(+(+a)), kind(-(-a)), kind(+u8+u8))
	m := map[any]int{A(1): 1, uint8(200): 2}
	fmt.Println(m[+a], m[+u8])
	fmt.Println([]any{+a, +u8, -i8}...)
}
