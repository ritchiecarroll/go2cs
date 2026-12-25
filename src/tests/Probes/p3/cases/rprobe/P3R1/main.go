package main

import (
	"fmt"
	"reflect"
)

type Name string

func (n Name) tag() string { return "Name:" + string(n) }

type Alias = Name

const cu = `c
u`
const ct Name = `c
t`
const cb = "\xfe"
const ctb Name = "\xfd"
const cj = cu + `
j`
const ctj = ct + `
k`
const ctj2 Name = `a
` + `b
`

var gv Name = `g
v`
var gj = ct + `
w`

func show(label string, v any) {
	if b, ok := v.(bool); ok {
		fmt.Println(label, b)
		return
	}
	fmt.Printf("%s %T %q\n", label, v, v)
}

func gen[T any](v T) string { return fmt.Sprintf("%T", v) }

func eq[T ~string](v T) bool {
	return v == `m
n`
}

func cat[T ~string](v T) T {
	return v + `
z` + "\xff"
}

func main() {
	n := Name(`m
n`)
	show("a1", n+`
x`+`
y`)
	show("a2", `p
`+`q
`+n)
	show("a3", `p
`+n+`
q`)
	show("a4", n+"\xff"+`
r`+"s")
	show("a5", "s"+`
t`+n+"\xff")
	show("a6", (`p
`+`q
`)+n)
	show("a7", n+(`p
`+"\xff"))
	show("b1", n+cu)
	show("b2", cu+n)
	show("b3", n == cu)
	show("b4", n+ct)
	show("b5", n == ct)
	show("b6", n+cb)
	show("b7", cb == n)
	show("b8", n+ctb)
	show("b9", n+cj)
	show("b10", ctj)
	show("b11", ctj2)
	show("b12", gv+gj)
	show("b13", ct+`
l`)
	show("b14", ct == `c
t`)
	show("b15", `c
t` != ct)
	show("b16", ctb+"\xfc")
	show("b17", ctb == "\xfd")
	show("c1", `r
`+"x")
	show("c2", `r
`)
	show("c3", "\xff"+`r
`)
	var a any = `i
` + n
	show("c4", a)
	show("c5", gen(n+`
g`))
	show("c6", gen(`g
`+"x"))
	show("c7", any(n) == `m
n`)
	show("c8", any(n) == any(Name(`m
n`)))
	var s string = `s
`
	show("c9", s+`
t`)
	show("c10", s == `s
`)
	acc := n
	acc += `
1` + `
2`
	acc += cu
	acc += "\xff" + `
3`
	show("d1", acc)
	switch acc {
	case `m
n`, "\xff", cu:
		fmt.Println("d2 no")
	case n + `
1` + `
2` + cu + "\xff" + `
3`:
		fmt.Println("d2 yes")
	}
	switch {
	case n == `m
n` && `m
n` == n:
		fmt.Println("d3 yes")
	}
	var al Alias = n
	show("e1", al+`
a`)
	show("e2", al == `m
n`)
	show("e3", eq(n))
	show("e4", cat(n))
	tg := reflect.StructTag("1")
	show("e5", tg+`
2`)
	show("e6", tg == "\xff")
	show("e7", (n + `
m`).tag())
	show("e8", (`m
` + n).tag())
	p := &n
	type box struct{ f Name }
	bx := box{f: n}
	arr := []Name{n}
	m := map[string]Name{"k": n}
	show("f1", *p+`
p`)
	show("f2", bx.f == `m
n`)
	show("f3", arr[0]+`
i`)
	show("f4", m["k"] != `m
n`)
	show("f5", min(n, `a
b`))
	show("f6", max(`z
z`, n))
	if n != `x
y` && !(n == "\xff") {
		fmt.Println("g1 yes")
	}
	for i := Name(""); i != "\xff"+`
`; i += `
` {
		i += "\xff"
		show("g2", i)
	}
}
