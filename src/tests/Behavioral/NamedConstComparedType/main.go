package main

import (
	"fmt"
	"math"
)

const (
	tenth = 0.1
	half  = 0.5
	two53 = 9007199254740992.0
	i2    = 2i
	a     = 1 + 2i
	b     = 1 - 2i
)

type temp float32
type phase complex64

func name(f float32) string {
	switch f {
	case half:
		return "half"
	case tenth:
		return "tenth"
	}
	return "none"
}

// An untyped constant takes the type of the value it is compared with, in a case label as in ==.
func main() {
	fmt.Println(name(0.1), name(0.5), name(0.2))

	f := float32(0.1)
	switch f {
	case tenth, half:
		fmt.Println("tenth")
		fallthrough
	case math.Pi:
		fmt.Println("and on")
	default:
		fmt.Println("none")
	}

	switch t := temp(0.1); t {
	case tenth:
		fmt.Println("temp")
	}

	n := int64(1<<53 + 1)
	switch n {
	case two53:
		fmt.Println("rounded")
	case two53 + 1:
		fmt.Println("exact")
	}

	m := map[float32]int{tenth: 1}
	c := make(chan float32, 1)
	c <- tenth
	fmt.Println(m[f], m[tenth], <-c == f, f == tenth, min(f, tenth) == f, max(tenth, f) == f)

	if i2 != 2i || i2*i2 != -4 {
		fmt.Println("no")
	}
	fmt.Println(a == b, a != b, a+b == 2, 2i == i2, i2 == 2, a == 1+2i)

	x := complex(1, 2)
	fmt.Println(x == a, x != b, a == x, a != x, x == a+b, x*a, i2-x)
	y := complex64(x)
	fmt.Println(y == a, a != y, y == i2)
	z := phase(y)
	fmt.Println(z == a, a != z, z*i2)
	switch x {
	case i2, a:
		fmt.Println("a")
	}
}
