package main

import "fmt"

type T1 = struct{ a int }
type T2 = struct {
	A int
	B []string
}

func mk() any     { return T1{1} }
func lit() any    { return struct{ a int }{2} }
func mk2() any    { return T2{A: 3} }
func ptr() any    { return &T1{4} }
func vr() any     { var t T1; t.a = 5; return t }
func gen[T any](v T) any { return v }

func which(v any) string {
	switch x := v.(type) {
	case struct{ a int }:
		return fmt.Sprint("lit ", x.a)
	case *struct{ a int }:
		return fmt.Sprint("ptr ", x.a)
	case struct {
		A int
		B []string
	}:
		return fmt.Sprint("T2 ", x.A)
	}
	return "none"
}

func alias(v any) string {
	switch x := v.(type) {
	case T1:
		return fmt.Sprint("T1 ", x.a)
	case *T1:
		return fmt.Sprint("*T1 ", x.a)
	case T2:
		return fmt.Sprint("T2 ", x.A)
	}
	return "none"
}

func multi(v any) string {
	switch v.(type) {
	case int, struct{ a int }:
		return "int or lit"
	case string, T2:
		return "string or T2"
	}
	return "none"
}

func main() {
	for _, v := range []any{mk(), lit(), mk2(), ptr(), vr(), gen(T1{6}), gen(struct{ a int }{7}), 1} {
		fmt.Println(which(v), "|", alias(v), "|", multi(v))
		_, a := v.(struct{ a int })
		_, b := v.(T1)
		fmt.Println(a, b, v == any(T1{1}), v == any(struct{ a int }{2}))
	}
}
