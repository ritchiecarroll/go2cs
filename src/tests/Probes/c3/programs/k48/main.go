package main

import "fmt"

type Num interface{ ~int | ~float64 | ~uint8 }

func plus[T Num](x T) T  { return +x }
func minus[T Num](x T) T { return -x }

type C complex128
type P uintptr

func main() {
	fmt.Println(plus(3), plus(1.5), plus(uint8(200)), minus(uint8(200)))
	var c C = 1 + 2i
	fmt.Printf("%T %v %T %v\n", +c, +c, -c, -c)
	var p P = 7
	fmt.Printf("%T %v\n", +p, +p)
}

const k P = 9

func kind(x any) string { return fmt.Sprintf("%T", x) }

func init() {
	var u uintptr = 3
	var c complex128 = 2i
	var c64 complex64 = 1
	fmt.Println(kind(+u), kind(+c), kind(+c64), kind(+k), +k, kind(+5), kind(+1.5), kind(+'a'), kind(+2i))
	var p P = +5
	q := -(+p)
	r := +(-p) + +p
	fmt.Println(p, q == -p, r)
}
