package main

import (
	"fmt"
	"time"
)

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}
type Float interface{ ~float32 | ~float64 }
type Number interface{ Integer | Float }

type Count int
type Celsius float64
type Handle uintptr
type MyByte uint8
type MyRune rune
type D2 time.Duration
type CountAlias = Count

type Box[T Number] struct{ v T }

func (b Box[T]) AsCount() Count { return Count(b.v) }

func ms[T Integer](v T) time.Duration { return time.Duration(v) * time.Millisecond }

func back[T Number](d time.Duration) T { return T(d) }

func plus[T Number](v T) Count { return Count(v+1) + 1 }

func list[T Number](xs []T) []Count { return []Count{Count(xs[0]), Count(xs[1])} }

func two[U, T Number](v T) Count { return Count(U(v)) }

func handle[T Integer](v T) Handle { return Handle(v) }

func narrow[T Number](v T) (MyByte, MyRune) { return MyByte(v), MyRune(v) }

func d2[T Number](v T) D2 { return D2(v) }

func alias[T Number](v T) CountAlias { return CountAlias(v) }

func nested[T Number](v T) float64 { return float64(Celsius(v)) / 2 }

func paren[T Number](v T) Count { return (Count)((v)) }

func cmp[T Number](v T) bool { return Count(v) > 2 && Celsius(v) < 100 }

func main() {
	fmt.Println(Box[float64]{2.9}.AsCount(), ms(int8(3)), back[float32](1500), back[int8](time.Duration(300)))
	fmt.Println(plus(2.7), plus(uint8(255)), list([]float32{1.9, -1.9}), two[int8](300.7), two[float32](int64(1<<40+1)))
	fmt.Println(handle(int8(-1)) == ^Handle(0), handle(uint16(7)))
	fmt.Println(narrow(300.9))
	fmt.Println(narrow(int64(-1)))
	fmt.Println(d2(2.5), alias(uint64(1<<63)), nested(int8(-3)), paren(9.99), cmp(3.5), cmp(uint8(200)))
}
