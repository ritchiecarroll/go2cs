package main

import "fmt"

type MyInt int
type MyStr string
type MySlice []int
type P struct{ X int }

func main() {
	var p *P
	vals := []any{int8(-1), uint(7), uintptr(9), float32(1.5), 2.0, 1e21, "s", 'r', byte(1), []byte("ab"), []string{"a"}, MyInt(3), MyStr("m"), MySlice{1}, p, &P{1}, struct{ A int }{1}, [2]int{}, true, nil, complex(1, 2), []any{1, "a", nil}, uint8(200), int64(-5)}
	for _, v := range vals {
		fmt.Printf("%#v | %v | %T\n", v, v, v)
	}
}
