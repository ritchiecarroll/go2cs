// Go assigns an unnamed struct value to such a type parameter, and back, and compares the two, with no conversion written.
package main

import (
	"fmt"

	"StructTypeParameterForms/lib"
)

func ret[T ~struct{ X, Y int }]() T { return struct{ X, Y int }{1, 2} }
func vari[T ~struct{ X, Y int }](v T) (int, int) {
	var u struct{ X, Y int } = v
	var t T = u
	u.X = 9
	t = struct{ X, Y int }{Y: 5}
	u = t
	return u.X, u.Y
}
func take[T ~struct{ X, Y int }](v T) T    { return v }
func arg[T ~struct{ X, Y int }]() T        { return take[T](struct{ X, Y int }{3, 4}) }
func cmpr[T ~struct{ X, Y int }](v T) bool { return v == struct{ X, Y int }{1, 2} }

func moves() {
	fmt.Println(ret[pt]())
	fmt.Println(vari(pt{1, 2}))
	fmt.Println(arg[pt](), cmpr(pt{1, 2}))
}

type gr struct {
	A [2]int
	S string
}

func same[T ~struct{ X, Y int }](v T) (bool, bool, bool) {
	u := struct{ X, Y int }{1, 2}
	return v == struct{ X, Y int }{1, 2}, u == v, v != u
}
func arr[T ~struct {
	A [2]int
	S string
}](v T) bool {
	return v == struct {
		A [2]int
		S string
	}{[2]int{1, 2}, "s"}
}

func compares() {
	fmt.Println(same(pt{1, 2}))
	fmt.Println(same(struct{ X, Y int }{1, 2}))
	fmt.Println(same(pt{2, 2}))
	fmt.Println(arr(gr{[2]int{1, 2}, "s"}))
}
func foreignNames[T ~struct {
	I interface{ Name() string }
	S struct{ N int }
	L []struct{ N int }
}](v T) string {
	n := named(v)
	return fmt.Sprint(n.I.Name(), n.S.N, n.L)
}

func fields() {
	fmt.Println(foreignNames(named{I: nm("n")}))
	fmt.Println(foreignNames(lib.Named{I: nm("n"), S: struct{ N int }{4}, L: []struct{ N int }{{1}}}))
}
