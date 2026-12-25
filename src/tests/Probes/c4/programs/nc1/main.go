package main

import "fmt"

type D int32

const named = 6

func sh(n int, v any) { fmt.Printf("%d %T %v\n", n, v, v) }

func gen[T any](v T) string { return fmt.Sprintf("%T", v) }

func main() {
	var i64, i, u8, f, d, u = int64(25), 25, uint8(25), 2.5, D(25), uint(9)
	a := -(3 &^ 1) + i64
	sh(1, a)
	b := (3 &^ 1) + i64
	sh(2, b)
	c := -3&^1 + i64
	sh(3, c)
	e := i64 + -(3 &^ 1)
	sh(4, e)
	g := -(3 & 1) + i64
	sh(5, g)
	h := -(3 | 1) * d
	sh(6, h)
	j := ^(3 ^ 1) + i
	sh(7, j)
	k := (3 &^ 1) + u8
	sh(8, k)
	l := -(3 + 1) + f
	sh(9, l)
	m := -(7 % 4) + i64
	sh(10, m)
	n := -(1 << 3) + i64
	sh(11, n)
	o := -(named &^ 1) + i64
	sh(12, o)
	p := -(3 &^ named) + d
	sh(13, p)
	q := +(3 &^ 1) + i64
	sh(14, q)
	r := (-(3 &^ 1)) + i64
	sh(15, r)
	s := -(-(3 &^ 1)) + i64
	sh(16, s)
	t := -(3&^1)*2 + i64
	sh(17, t)
	v := (7 &^ 1) - u
	sh(18, v)
	w := []any{-(3 &^ 1) + i64, -(5 &^ 1) + d}
	sh(19, w[0])
	sh(20, w[1])
	fmt.Println(gen(-(3 &^ 1)+i64), gen((3&^1)+u8), gen(-(3&^1)))
	x := map[string]int64{"a": -(3 &^ 1) + i64}
	sh(21, x)
	var y any = -(3 &^ 1) + i64
	sh(22, y)
	z := -(3 &^ 1) == i64
	sh(23, z)
	aa := i64 >> (3 &^ 1)
	sh(24, aa)
	bb := func() any { return -(3 &^ 1) - d }
	sh(25, bb())
	switch cc := -(3 &^ 1) + i64; any(cc).(type) {
	case int64:
		fmt.Println("int64")
	default:
		fmt.Println("other")
	}
	dd := -(3 &^ 1)
	sh(26, dd)
	ee := -(3 &^ 1) + 'a'
	sh(27, ee)
	ff := -(3 &^ 1) + 1.0
	sh(28, ff)
}
