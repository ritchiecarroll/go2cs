package main

import "fmt"

type flag bool

func (f flag) Say() string { return "flag" }

func call(f func() any) any        { return f() }
func use[T any](f func() T) string { var v any = f(); return fmt.Sprintf("%T", v) }

func main() {
	n := 3
	fmt.Println(use(func() int { return 1 + 2 }), use(func() float64 { return 3 / 2 }), use(func() flag { return n > 2 }))
	fmt.Println(call(func() any { return 1 + 2 }))
	f := func() int { return 1 + 2 }
	g := func() flag { return n > 2 }
	var fv, gv any = f, g
	fmt.Printf("%T %T\n", fv, gv)
	m := map[any]int{f(): 7}
	fmt.Println(m[3])
	x := []any{f(), g()}
	fmt.Printf("%T %T\n", x[0], x[1])
	fmt.Println(func() any { return f() }())
}
