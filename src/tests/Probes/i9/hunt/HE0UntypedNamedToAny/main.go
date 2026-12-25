package main

import "fmt"

const ci = 3
const cf = 1.5
const cr = 'x'
const cc = 2 + 3i
const cb = true
const cs = "s"

func show(v any) { fmt.Printf("%v %T\n", v, v) }

func main() {
	fmt.Printf("%v %T|%v %T|%v %T|%v %T|%v %T|%v %T\n", ci, ci, cf, cf, cr, cr, cc, cc, cb, cb, cs, cs)
	show(ci)
	show(cf)
	show(cr)
	show(cc)
	var a any = cc
	fmt.Println(a, cc*2, -cc)
	x := []any{cc, cf}
	fmt.Println(x)
	m := map[string]any{"c": cc}
	fmt.Println(m)
}
