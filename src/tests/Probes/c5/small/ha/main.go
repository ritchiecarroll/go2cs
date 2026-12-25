package main

import (
	"fmt"
	"math"
)

type Small uint8
type Name string

func two[T any](a, b T) T    { return b }
func vari[T any](v ...T) T   { return v[len(v)-1] }
func all(v ...Name) int      { return len(v) }
func conv[T any](f float64) T {
	var z T
	switch any(z).(type) {
	}
	return z
}

const none = ""

func main() {
	fs := []float64{-1, 300, 40000, 70000, 5e9, 1e19, 1e300, math.Inf(1), math.Inf(-1), math.NaN(), -200, -40000, 1e10}
	for _, f := range fs {
		fmt.Println(f, "i8", int8(f), "u8", uint8(f), "i16", int16(f), "u16", uint16(f), "i32", int32(f), "u32", uint32(f), "i64", int64(f), "u64", uint64(f))
		fmt.Println(f, "via int64: i8", int8(int64(f)), "u8", uint8(int64(f)), "u16", uint16(int64(f)), "i32", int32(int64(f)), "u32", uint32(int64(f)), "u64", uint64(int64(f)))
	}
	x := two(Small(5), 200+50)
	x += 10
	fmt.Printf("%T %v\n", x, x)
	fmt.Printf("%T %T %T %T\n", two(Small(5), 1+2), two(Small(5), (3)), two(Small(5), 3), vari(Small(5), 1+2))
	fmt.Printf("%T %T\n", two[Small](Small(5), 1+2), two(Small(5), Small(1+2)))
	fmt.Println(all("", "x"), all("a"+"b"), all("a"+"b", "x"), all(""), all("x", Name("")), all("x", none))
}
