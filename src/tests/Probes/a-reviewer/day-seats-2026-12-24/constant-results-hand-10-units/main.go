// Func literals with constant returns in the shapes around the single result: several results, mixed arms, nested
// literals, generics, defer, named results, literals kept as values.
package main

import (
	"fmt"
	"time"
)

type MyInt int
type MyU8 uint8
type MyF float64
type Level int8

const k = 4

func infer[T any](f func() T) string             { return fmt.Sprintf("%T", f()) }
func infer1[A, T any](f func(A) T, a A) string   { return fmt.Sprintf("%T", f(a)) }
func inferPair[T, U any](f func() (T, U)) string { a, b := f(); return fmt.Sprintf("%T %T", a, b) }
func kindOf(v any) string {
	switch v.(type) {
	case int:
		return "int"
	case int8:
		return "int8"
	case int32:
		return "int32"
	case int64:
		return "int64"
	case uint8:
		return "uint8"
	case float64:
		return "float64"
	case MyInt:
		return "MyInt"
	case MyU8:
		return "MyU8"
	case MyF:
		return "MyF"
	case Level:
		return "Level"
	case time.Duration:
		return "Duration"
	}
	return fmt.Sprintf("other %T", v)
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func u0001() string {
	f := func() (MyInt, int8, float32, string) { return 1 + 2, 3, 1 << 2, "s" }
	a, b, c, d := f()
	g := func() (int64, MyU8) { return 1 << 40, 'a' + 1 }
	x, y := g()
	return fmt.Sprintf("%T %T %T %T %v %v %v|%T %T %v %v|%s|%T", a, b, c, d, a, b, c, x, y, x, y, inferPair(func() (MyF, int16) { return 6 / 2.0, 1 + 1 }), f)
}

func u0002() string {
	f := func(c bool) int64 {
		if c {
			return 7
		}
		return 1 + 2
	}
	g := func(c int) MyInt {
		switch c {
		case 0:
			return 1
		case 1:
			return 2 * 3
		}
		return k
	}
	h := func(c bool) uint8 {
		for i := 0; i < 3; i++ {
			if c {
				return 'x'
			}
		}
		return 1 << 7
	}
	return fmt.Sprintf("%T %v %v|%T %v %v %v|%T %v %v|%s %s %s", f(true), f(true), f(false), g(0), g(0), g(1), g(2), h(true), h(true), h(false), kindOf(f(false)), kindOf(g(1)), kindOf(h(false)))
}

func u0003() string {
	f := func() int64 {
		g := func() int8 { return 1 + 1 }
		h := func() MyF { return 3 }
		return int64(g()) + 1<<2 + int64(h())
	}
	outer := func() func() Level {
		return func() Level { return 2 * 2 }
	}
	inner := func() int16 { return func() int16 { return 100 + 28 }() }
	return fmt.Sprintf("%T %v|%T %v %T|%T %v", f(), f(), outer()(), outer()(), outer(), inner(), inner())
}

func u0004() string {
	return fmt.Sprint(infer(func() int { return 1 + 2 }), infer(func() int64 { return 1 << 3 }), infer(func() MyInt { return 5 }), infer(func() uint8 { return 'a' + 1 }), infer(func() float32 { return 1 / 2.0 }),
		infer(func() time.Duration { return 2 * 1e9 }), infer1(func(s string) Level { return 1 + 1 }, "a"), infer1(func(n int) int64 { return 10 - 3 }, 1), " ", infer(func() complex64 { return 1 + 2i }), infer(func() rune { return 'a' + 1 }), infer(func() byte { return 1 + 1 }))
}

func u0005() string {
	var r []string
	func() {
		defer func() { r = append(r, "plain") }()
		defer func() {
			v := func() MyInt { return 2 * 3 }()
			r = append(r, fmt.Sprintf("%T=%v", v, v))
		}()
		x := func() int64 { return 1 + 2 }()
		r = append(r, fmt.Sprintf("%T=%v", x, x))
	}()
	y := func() uint16 { return 1 << 9 }()
	return fmt.Sprint(r, fmt.Sprintf(" %T=%v %s", y, y, kindOf(func() Level { return -1 * 2 }())))
}

func u0006() string {
	f := func() (n int16) {
		n = 1 + 2
		return
	}
	g := func() (n MyInt) { return 1 + 2 }
	h := func() (n int64, err error) { return 1 << 33, nil }
	i := func() (n uint8) {
		defer func() { n += 1 }()
		return 'a' + 1
	}
	a, _ := h()
	return fmt.Sprintf("%T=%v %T=%v %T=%v %T=%v", f(), f(), g(), g(), a, a, i(), i())
}

func u0007() string {
	fs := []any{func() int { return 1 + 2 }, func() MyInt { return 7 }, func() uint8 { return 1 << 3 }, func() float32 { return 1 }, func() time.Duration { return 3 * 1e9 }}
	r := ""
	for _, f := range fs {
		r += fmt.Sprintf("%T;", f)
	}
	a, ok1 := fs[0].(func() int)
	b, ok2 := fs[1].(func() MyInt)
	_, ok3 := fs[0].(func() int32)
	c, ok4 := fs[4].(func() time.Duration)
	st := struct{ f func() int64 }{func() int64 { return 2 + 2 }}
	m := map[string]func() Level{"k": func() Level { return 1 + 1 }}
	return r + fmt.Sprint(a(), ok1, b(), ok2, ok3, c(), ok4, st.f(), m["k"](), kindOf(st.f()), kindOf(m["k"]()))
}

func u0008() string {
	f := func() int { return 1 + 2 }
	g := func() MyInt { return 1 + 2 }
	m := map[any]string{3: "int", MyInt(3): "MyInt", int32(3): "int32", int64(3): "int64"}
	h := func() int64 { return 3 }
	i := func() int32 { return 1 + 2 }
	var a any = f()
	return fmt.Sprint(m[f()], m[g()], m[h()], m[i()], a == 3, a == any(int32(3)), any(g()) == any(MyInt(3)), any(g()) == any(3), kindOf(f()), kindOf(g()), kindOf(i()))
}

func u0009() string {
	ch := make(chan any, 4)
	ch <- func() int8 { return 1 + 2 }()
	ch <- func() MyU8 { return 2 * 2 }()
	ch <- func() float64 { return 1 << 3 }()
	ch <- func() time.Duration { return 1500 * 1e6 }()
	return fmt.Sprintf("%T %T %T %v", <-ch, <-ch, <-ch, <-ch)
}

func u0010() string {
	var a int = 6 / 2.0
	var b int64 = 10 / 4.0 * 2
	c := uint8(9 / 3.0)
	const half = 0.5
	var d int32 = 1 / half
	e := MyInt(7.0 / 2 * 2)
	var f float64 = 6 / 2.0
	g := 6 / 4.0
	var h int = 2.0 / 0.5
	return fmt.Sprintf("%v %v %v %v %v %v %v %T %T %v", a, b, c, d, e, f, g, g, a, h)
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
}
