package main

import (
	"fmt"
	"time"
)

// The constraints as golang.org/x/exp/constraints spells them: each set is reached through named terms.
type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

type Integer interface{ Signed | Unsigned }

type Float interface{ ~float32 | ~float64 }

type Ordered interface{ Integer | Float | ~string }

// A user's own number, built from the two.
type Number interface{ Integer | Float }

type Celsius float64

type Count int

// 1. Comparison with a constant: silently false in the converted program before the fix.
func isZero[T Number](v T) bool { return v == 0 }

func nonZero[T Integer](v T) bool { return v != 0 }

// 2. Arithmetic and ordering against constants, and a constant returned as T.
func scale[T Number](v T) T { return v*2 + 1 }

func big[T Number](v T) bool { return v > 100 }

func hundred[T Float]() T { return 100 }

// 3. Conversions out of and into T.
func toFloat[T Number](v T) float64 { return float64(v) }

func fromInt[T Number](n int) T { return T(n) }

// 3b. Conversions out of a set that admits a float: to a basic integer, and from one type parameter to another.
func toInt[T Number](v T) int { return int(v) }

func toInt8[T Number](v T) int8 { return int8(v) }

func convert[U, T Number](v T) U { return U(v) }

// 3c. A numeric type parameter converted to a NAMED numeric type (COORD 005900Z FOUND A).
func toDuration[T Integer](v T) time.Duration { return time.Duration(v) }

func toCount[T Number](v T) Count { return Count(v) }

func toCelsius[T Number](v T) Celsius { return Celsius(v) }

// 4. A slice literal of T.
func firstThree[T Integer]() []T { return []T{1, 2, 3} }

// 5. Ordered: comparisons of two T values, and against a constant of the set.
func least[T Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// 6. A slice set and a map set through a named term.
type Ints interface{ ~[]int }

type Ints2 interface{ Ints }

func head[S Ints2](s S) int { return s[0] }

type Maps interface{ ~map[string]int }

type Maps2 interface{ Maps }

func lookup[M Maps2](m M) int { return m["a"] }

// 7. A string-or-bytes set through named terms (P3's item B).
type Str interface{ ~string }

type Bytes interface{ ~[]byte }

type Seq interface{ Str | Bytes }

func firstByte[T Seq](t T) byte { return t[0] }

func size[T Seq](t T) int { return len([]byte(t)) }

// 9. What GO2CS2018 lets through (P3 024626Z): two values of a complex-admitting set compared, a switch over one with a
// value label, a constant compared over a set with no complex term, a constant on a concrete complex128, and the two
// near misses of the declaration form (P3 032334Z): a variable declared from a value over a complex-admitting set, and
// one declared from a constant over a set with no complex term.
type Cplx interface{ ~complex64 | ~complex128 }

type MyC complex128

func sameC[T Cplx](a, b T) bool { return a == b }

func pickC[T Cplx](v, w T) int {
	switch v {
	case w:
		return 1
	}
	return 0
}

func isOne[T Number](v T) bool { return v == 1 }

func one128(v complex128) bool { return v == 1 }

func declNum[T Number](v T) bool {
	var o T = 1
	return v == o
}

func declVal[T Cplx](v, w T) bool {
	var o T = w
	return v == o
}

// A union with `any` admits every type, whatever stands beside it and however it is reached: the terms beside the
// `any` restrict nothing (hugo's hmaps.LookupEqualFold[T any | string]).
type AnyOrString interface{ any | string }

type NamedAny interface{ AnyOrString }

func lookupAny[T any | string](m map[string]T, key string) (T, bool) {
	v, ok := m[key]
	return v, ok
}

func twice[T AnyOrString](v T) []T { return []T{v, v} }

func zeroOf[T NamedAny](v T) (z T) { return }

func count[T any | int](v ...T) int { return len(v) }

func show[T []int | any](v T) string { return fmt.Sprint(v) }

func same[T ~int | any | ~string](v T) T { return v }

type entry[K comparable, V any | string] struct {
	key K
	val V
}

func (e entry[K, V]) value() V { return e.val }

func unionWithAny() {
	a, ok := lookupAny(map[string]any{"a": 3}, "a")
	s, _ := lookupAny(map[string]string{"a": "b"}, "a")
	c, _ := lookupAny(map[string]Celsius{"a": 1.5}, "a")
	fmt.Println(a, ok, s, c)
	fmt.Println(twice[any](5), twice("y"), twice(6), zeroOf(7), zeroOf("gone") == "")
	fmt.Println(count[any](1, "2"), count(1, 2, 3), count("a"))
	fmt.Println(show[any](8), show([]int{1, 2}), show("s"), show(true))
	fmt.Println(same[any](9), same("z"), same(1.5), same(Count(3)))
	fmt.Println(entry[string, any]{"k", 14}.value(), entry[int, string]{1, "v"}.value(), entry[int, Celsius]{1, 4}.value())
}

func main() {
	fmt.Println(isZero(0), isZero(int8(0)), isZero(uint64(3)), isZero(float32(0)), isZero(0.5), isZero(Count(0)), isZero(Celsius(0)))
	fmt.Println(nonZero(0), nonZero(int8(-1)), nonZero(uint64(0)), nonZero(Count(7)))
	fmt.Println(scale(3), scale(int8(4)), scale(uint64(5)), scale(float32(1.5)), scale(2.25), scale(Count(6)), scale(Celsius(0.5)))
	fmt.Println(big(101), big(int8(100)), big(uint64(200)), big(float32(100.5)), big(99.0), big(Count(1000)), big(Celsius(37)))
	fmt.Println(hundred[float32](), hundred[float64](), hundred[Celsius]())
	fmt.Println(toFloat(7), toFloat(int8(-2)), toFloat(uint64(9)), toFloat(float32(0.25)), toFloat(Count(3)), toFloat(Celsius(1.5)))
	fmt.Println(fromInt[int](4), fromInt[int8](5), fromInt[uint64](6), fromInt[float32](7), fromInt[float64](8), fromInt[Count](9), fromInt[Celsius](10))
	fmt.Println(firstThree[int](), firstThree[int8](), firstThree[uint64](), firstThree[Count]())
	fmt.Println(least(3, 2), least(int8(-1), int8(1)), least(uint64(7), 9), least(float32(2.5), 1.5), least(Celsius(5), 6), least("b", "a"))
	fmt.Println(head([]int{4, 5}), lookup(map[string]int{"a": 7}))
	fmt.Println(firstByte("go"), firstByte([]byte("x")), size("héllo"), size([]byte{1, 2}))
	fmt.Println(toInt(7), toInt(int8(-2)), toInt(uint64(9)), toInt(float32(-2.5)), toInt(-3.7), toInt(Count(4)), toInt(Celsius(2.9)))
	fmt.Println(toInt8(100), toInt8(-1.5), toInt8(Celsius(-7.9)), toInt8(uint64(12)))
	fmt.Println(convert[int](-3.7), convert[float32](5), convert[Count](Celsius(2.5)), convert[Celsius](Count(-4)), convert[uint64](float32(8.75)))
	fmt.Println(convert[float64](uint64(1<<63)), convert[int64](int64(-1<<62-1)), convert[float64](int8(-128)))
	fmt.Println(toDuration(1500), toDuration(int8(-2)), toDuration(uint64(7)), toDuration(Count(3)))
	fmt.Println(toCount(7), toCount(int8(-2)), toCount(uint64(9)), toCount(float32(2.9)), toCount(-3.7), toCount(Celsius(4.5)))
	fmt.Println(toCelsius(7), toCelsius(int8(-2)), toCelsius(uint64(9)), toCelsius(float32(2.5)), toCelsius(-3.75), toCelsius(Count(6)))
	fmt.Println(sameC(complex(1, 2), complex(1, 2)), sameC(complex64(1i), complex64(2i)), sameC(MyC(3), MyC(3)))
	fmt.Println(pickC(complex(1, 0), complex(1, 0)), pickC(complex64(1), complex64(2)), pickC(MyC(1i), MyC(1i)))
	fmt.Println(isOne(1), isOne(int8(1)), isOne(1.5), isOne(Celsius(1)), one128(complex(1, 0)), one128(1i))
	fmt.Println(declNum(1), declNum(int8(2)), declNum(1.0), declNum(Celsius(1)))
	fmt.Println(declVal(complex(1, 2), complex(1, 2)), declVal(complex64(1i), complex64(2i)), declVal(MyC(3), MyC(3)))
	unionWithAny()
}
