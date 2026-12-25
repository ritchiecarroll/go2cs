package main

import "fmt"

// A constant that holds a bit operation over literals, beside a variable: `-(3 &^ 1) + n`. The sum has the variable's type, for %T,
// a type switch, a generic function and an interface. It was golib's untyped wrapper.
type bdistance int32

func bshow(what string, v any) { fmt.Printf("%s %T %v\n", what, v, v) }

func btype[T any](v T) string { return fmt.Sprintf("%T", v) }

func bitConstants() {
	i64, i, u8, f, d, u := int64(25), 25, uint8(25), 2.5, bdistance(25), uint(9)
	a := -(3 &^ 1) + i64
	bshow("negated", a)
	b := i64 + -(3 | 8)
	bshow("on the right", b)
	c := (-(3 & 1)) - i64
	bshow("in parentheses", c)
	e := -(3^1)*2 + i64
	bshow("multiplied", e)
	g := -(3 | 1) * d
	bshow("defined type", g)
	h := (3|1)*2 + u8
	bshow("uint8", h)
	j := (3&^1)*3 + f
	bshow("float64", j)
	k := (7|8)<<2 - u
	bshow("shifted", k)
	l := ^(3 ^ 1) + i
	bshow("complement", l)
	bshow("argument", -(5&^1)+i64)
	fmt.Println(btype(-(3&^1)+i64), btype((3|1)*2+d), []any{-(3 & 1) + i64}, map[string]any{"k": -(3 &^ 1) * i64})
	switch v := any(-(6 | 1) + i64).(type) {
	case int64:
		fmt.Println("int64", v)
	default:
		fmt.Printf("%T\n", v)
	}

	// A mask with a sign, and a negative one, for an unsigned value.
	w := uint64(90)
	fmt.Println(w&^+(14&51), w&^((60^3)&^-(5|1)), u&^+(3|4))
	fmt.Println(-(3&^1) == i64, -(3|24)+i64 < 0, i64/(6|1)%(3|4))
}
