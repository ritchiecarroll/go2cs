package main

import (
	"errors"
	"fmt"
)

type Shape interface{ Area() float64 }

type Sq struct{ s float64 }

func (q Sq) Area() float64 { return q.s * q.s }

// P3's FOUND (053815Z): the guard variable used in a `case nil:` arm.
func describe(x any) string {
	switch v := x.(type) {
	case nil:
		return fmt.Sprintf("nil %v %T %t", v, v, v == nil)
	case int:
		return fmt.Sprintf("int %d", v+1)
	default:
		return fmt.Sprintf("other %v", v)
	}
}

// A non-empty interface guard: v is nil at the interface type.
func shape(s Shape) string {
	switch v := s.(type) {
	case nil:
		var w Shape = v
		return fmt.Sprintf("nil shape %v %t", w, w == nil)
	case Sq:
		return fmt.Sprintf("sq %.1f", v.Area())
	}
	return "?"
}

// nil beside a type in one clause (already declared today), and nil last.
func mixed(x any) string {
	switch v := x.(type) {
	case string:
		return "string " + v
	case nil, bool:
		return fmt.Sprintf("nil-or-bool %v", v)
	}
	return "none"
}

// The nil arm assigns to v and passes it on.
func reassign(err error) string {
	switch v := err.(type) {
	case nil:
		v = errors.New("was nil")
		return v.Error()
	default:
		return "err " + v.Error()
	}
}

// A nil arm that does not read v (the shape std has, which must not move).
func quiet(x any) string {
	switch v := x.(type) {
	case nil:
		return "quiet nil"
	case int:
		return fmt.Sprint("quiet int ", v)
	}
	return "quiet other"
}

func main() {
	for _, x := range []any{nil, 4, "s"} {
		fmt.Println(describe(x))
	}
	fmt.Println(shape(nil), shape(Sq{2}))
	for _, x := range []any{"a", nil, true, 3} {
		fmt.Println(mixed(x))
	}
	fmt.Println(reassign(nil), reassign(errors.New("boom")))
	fmt.Println(quiet(nil), quiet(1), quiet(2.5))
	fmt.Println(impure(nil))
	fmt.Println(impure(1))
}

var calls int

func next(x any) any {
	calls++
	return x
}

// An impure guard is evaluated once, though the nil arm re-binds v from it.
func impure(x any) string {
	switch v := next(x).(type) {
	case nil:
		return fmt.Sprint("impure nil ", v, " calls ", calls)
	}
	return fmt.Sprint("impure other calls ", calls)
}
