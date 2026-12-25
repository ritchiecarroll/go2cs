package main

import "fmt"

type MyBool bool

type MyStr string

type MyInt int

func is[T ~bool](v T) (T, bool) { x, ok := any(v).(T); return x, ok }

func sw[T ~bool](v T) string {
	switch any(v).(type) {
	case T:
		return "T"
	case bool:
		return "bool"
	}
	return "no"
}

func typ[T ~bool](v T) string { return fmt.Sprintf("%T", v) }

func boxed[T ~bool](v T) any { return v }

func not[T ~bool](v T) T { return !v }

func and[T ~bool](v, w T) T { return v && w || !v }

func str[T ~string](v T) (string, bool) { _, ok := any(v).(T); return fmt.Sprintf("%T", any(v)), ok }

func num[T ~int](v T) (string, bool) { _, ok := any(v).(T); return fmt.Sprintf("%T", any(v)), ok }

func main() {
	fmt.Println(is(MyBool(true)))
	fmt.Println(is(true))
	fmt.Println(sw(MyBool(true)), sw(false), typ(MyBool(true)), typ(true))
	_, ok := boxed(MyBool(true)).(MyBool)
	fmt.Println(ok, not(MyBool(true)), and(MyBool(true), MyBool(false)))
	fmt.Println(str(MyStr("x")))
	fmt.Println(num(MyInt(1)))
}
