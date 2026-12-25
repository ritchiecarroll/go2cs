// A sign before a quotient of float constants where an integer is wanted, and where one is not.
package main

import (
	"fmt"
	"time"
)

type percent int

type small uint8

const (
	half       = 2.0
	k    int   = -(8 / 2.0)
	u    uint8 = +(510 / 2.0)
	big  uint64 = -(-(1 << 62) / 0.5)
	low  int64  = -((1 << 62) / 0.5)
)

func take(n int) int           { return n }
func take64(n int64) int64     { return n }
func takeP(p percent) percent  { return p }
func takeS(s small) small      { return s }
func takeF(f float64) float64  { return f }
func kind(v any) string        { return fmt.Sprintf("%T:%v", v, v) }

func pick() int { return -(6 / 2.0) }

func main() {
	x := 7

	// 1: the quotient's forms, at int
	fmt.Println(1, take(-(4.0 / 2)), take(-(8 / 2.0)), take(+(9 / 3.0)), take(-(-(6 / 2.0))), take(-(4.0 / half)), take(-(half / 0.5)), take(-(1 / 0.25)), take(-(4.0/2) * 3), take(-(9 / 2.0) * 2))

	// 2: other integer types, constants, a result
	var d time.Duration = -(3e9 / 2.0)
	fmt.Println(2, take64(-(1e18 / 0.5)), takeP(-(8 / 2.0)), takeS(+(510 / 2.0)), d, k, u, big, low, pick(), kind(k), kind(u), kind(big))

	// 3: arithmetic with a variable: Go computes in int
	fmt.Println(3, x*-(4.0/2), x/-(4.0/2), x%-(-(6/2.0)), x+-(4.0/2), x- -(4.0/2), x<<+(4.0/2), x == -(-(14/2.0)), x > -(4.0/2), kind(x*-(4.0/2)), kind(x/-(4.0/2)))

	// 4: indexes, lengths, a shift count, a case, a compound assignment
	var arr [-(-(6 / 2.0))]int
	sl := make([]int, +(8/2.0), -(-(16 / 2.0)))
	arr[-(-(4/2.0))] = 5
	sl[+(2/2.0)] = 6
	y := 100
	y += -(4.0 / 2)
	y *= -(-(6 / 2.0))
	sw := "none"
	switch x - 9 {
	case -(4.0 / 2):
		sw = "minus two"
	}
	fmt.Println(4, len(arr), arr, len(sl), cap(sl), sl[:2], y, sw, 1<<-(-(4.0/2)), arr[len(arr)+-(2/2.0)])

	// 5: where an integer is not wanted the value stays a float
	var f float64 = -(4.0 / 2)
	var g float32 = -(3 / 2.0)
	h := -(4.0 / 2)
	var a any = -(4.0 / 2)
	fmt.Println(5, f, g, h, kind(h), kind(a), kind(-(4.0 / 2)), kind(-(1.0 / 4)), takeF(-(4.0 / 2)), takeF(-(1 / half)), f*-(1/half), kind(float32(-(4.0 / 2))), kind(int8(-(4.0 / 2))), kind(percent(+(4.0 / 2))))

	// 6: literals and conversions
	ints := []int{-(4.0 / 2), +(9 / 3.0), -(-(6 / 2.0))}
	ps := map[percent]small{-(4.0 / 2): +(6 / 2.0)}
	st := struct {
		A int
		B int64
	}{-(4.0 / 2), -(1e3 / 0.5)}
	fmt.Println(6, ints, ps, st, int(-(4.0 / 2)), int64(-(4.0/2))+1, time.Duration(-(4.0/2))*time.Second)
}
