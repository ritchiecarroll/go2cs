// A type parameter whose type set is bool: constants, comparisons, logical operations, conditions and conversions.
package main

import (
	"errors"
	"fmt"
)

type flag bool

func (f flag) String() string {
	if f {
		return "up"
	}
	return "down"
}

type nested flag

type boolean interface{ ~bool }

func isTrue[T ~bool](v T) (bool, bool, bool) { return v == true, true != v, v == (1 > 2) }

func label[T boolean](v T) string {
	switch v {
	case true:
		return "on"
	case false:
		return "off"
	}
	return "neither"
}

func logic[T ~bool](a, b T, s string) []T {
	c := !a && b || s == "x"
	d := !(a || b)
	var e T = s != "x"
	const yes = true
	if !a {
		c = yes
	}
	if a && (b) || len(s) > 9 {
		e = false
	}
	a = !!a
	return []T{a, b, c, d, e, a == b, true, !(a == b)}
}

func loop[T ~bool](v T) (n int) {
	for ; !v; n++ {
		v = n > 2
	}
	for v {
		v = false
		n += 10
	}
	return
}

func convert[T, U ~bool](v T, b bool, f flag) (T, T, T, U, bool, flag, nested) {
	return T(b), T(f), T(!b && len("x") == 1), U(v), bool(v), flag(v), nested(!v)
}

type option[T ~bool] struct {
	name string
	v    T
	err  error
}

func (o *option[T]) toggle() T {
	o.v = !o.v
	return o.v
}

func (o option[T]) when(yes, no func() T) T {
	if o.v {
		return yes()
	}
	return no() && true
}

func count[T ~bool](vs ...T) (n int) {
	for _, v := range vs {
		if v {
			n++
		}
	}
	return
}

func parse[T ~bool](s string) (v T, err error) {
	switch {
	case s == "yes" && bool(!v):
		return true, nil
	case s == "no":
		return
	}
	return false, errors.New("parse " + s)
}

// own and kind look at the value through an interface, which holds the type argument's own type.
func own[T ~bool](v T) (string, bool) {
	_, ok := any(v).(T)
	return fmt.Sprintf("%T", any(v)), ok
}

func kind[T ~bool](v T) string {
	switch any(v).(type) {
	case fmt.Stringer:
		return "Stringer"
	case bool:
		return "bool"
	case T:
		return "T"
	}
	return "neither"
}

func main() {
	fmt.Println(own(true))
	fmt.Println(own(flag(true)))
	fmt.Println(kind(true), kind(flag(true)), kind(nested(true)))
	fmt.Println(isTrue(true))
	fmt.Println(isTrue(flag(true)))
	fmt.Println(isTrue(nested(false)))
	fmt.Println(label(true), label(flag(true)), label(flag(false)), label(nested(true)))
	for i := range 4 {
		fmt.Println(logic(flag(i&1 == 0), flag(i&2 == 0), "x"), logic(i&1 == 0, i&2 == 0, "longer text"))
	}
	fmt.Println(loop(false), loop(flag(true)))
	fmt.Println(convert[flag, nested](true, false, true))
	fmt.Println(convert[bool, flag](false, true, false))
	o := option[flag]{name: "o"}
	fmt.Println(o.toggle(), o.v, o)
	fmt.Println(o.when(func() flag { return false }, func() flag { return true }), o.toggle(),
		o.when(func() flag { return false }, func() flag { return true }))
	fmt.Println(count[flag](true, false, true), count[nested]())
	for _, s := range []string{"yes", "no", "what"} {
		v, err := parse[flag](s)
		fmt.Printf("%v %T %v\n", v, v, err)
	}
	m := map[any]int{flag(true): 1, true: 2}
	k, _ := parse[flag]("yes")
	fmt.Println(m[k], m[bool(k)])
}
