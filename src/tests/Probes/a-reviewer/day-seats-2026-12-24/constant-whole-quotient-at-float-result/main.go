// A func literal with a floating result whose return is a constant expression of whole numbers.
package main

import "fmt"

const two = 2

func kind(v any) string {
	switch v.(type) {
	case float64:
		return "float64"
	case float32:
		return "float32"
	case int32:
		return "int32"
	case int:
		return "int"
	}
	return fmt.Sprintf("other %T", v)
}

func main() {
	a := func() float64 { return 1 / 2 }
	b := func() float32 { return 3 / 2 }
	c := func() float64 { return 7 / 2 * 2 }
	d := func() float64 { return (1 + 2) / 2 }
	e := func() float64 { return 10 % 4 }
	f := func() float64 { return 1 / 2.0 }
	g := func() float64 { return 9 / two }
	h := func() float64 { return -7 / 2 }
	i := func() float32 { return 1 << 4 / 3 }
	j := func() float64 { return 2 * 3 }
	fmt.Printf("a %T %v %s %T\n", a(), a(), kind(a()), a)
	fmt.Printf("b %T %v %s %T\n", b(), b(), kind(b()), b)
	fmt.Printf("c %T %v %s %T\n", c(), c(), kind(c()), c)
	fmt.Printf("d %T %v %s %T\n", d(), d(), kind(d()), d)
	fmt.Printf("e %T %v %s %T\n", e(), e(), kind(e()), e)
	fmt.Printf("f %T %v %s %T\n", f(), f(), kind(f()), f)
	fmt.Printf("g %T %v %s %T\n", g(), g(), kind(g()), g)
	fmt.Printf("h %T %v %s %T\n", h(), h(), kind(h()), h)
	fmt.Printf("i %T %v %s %T\n", i(), i(), kind(i()), i)
	fmt.Printf("j %T %v %s %T\n", j(), j(), kind(j()), j)
	m := map[any]string{float64(0): "float64", int32(0): "int32"}
	fmt.Println(m[a()], a()/2 == 0, any(a()) == any(float64(0)))
}
