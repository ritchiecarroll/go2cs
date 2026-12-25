package main

import "fmt"

func main() {
	a := 1
	b := 1.0
	c := 'a'
	d := 1i
	e := true
	f := "s"
	g := 1 << 3
	h := 'a' + 1
	i := 1 + 1.0
	j := 1 + 'a'
	k := 2.0 * 3
	l := 1e3
	m := 0x10
	n := 1_000
	o := 'a' * 2.0
	var p any = 1
	var q any = 1.5
	var r any = 'x'
	for _, v := range []any{a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p, q, r} {
		fmt.Printf("%T %v\n", v, v)
	}
	fmt.Printf("%T %T %T\n", 1, 2.5, 'z')
}
