// What Go allows for a type parameter over a struct type, `[T ~struct{ X, Y int }]`, beyond row StructTypeSetConstraint.
package main

import "fmt"

type point struct{ X, Y int }
type vec struct{ X, Y int }
type cells struct{ Cells [3]int }
type temp struct{ Cells [3]int }
type anon struct {
	A struct{ N int }
	I interface{ Name() string }
}
type anon2 struct {
	A struct{ N int }
	I interface{ Name() string }
}

func a[T ~struct{ X, Y int }](v T) point     { return point(v) }
func b[T ~struct{ X, Y int }](p point) T     { return T(p) }
func c[T ~struct{ X, Y int }]() T            { return T{X: 5} }
func d[T ~struct{ X, Y int }]() T            { return T{1, 2} }
func e[T ~struct{ X, Y int }](v T) int       { return struct{ X, Y int }(v).Y }
func f[T ~struct{ X, Y int }]() T            { return T(struct{ X, Y int }{1, 2}) }
func g[T ~struct{ Cells [3]int }](v T) cells { return cells(v) }
func h[T ~struct{ Cells [3]int }](v cells) T { return T(v) }
func i[T ~struct {
	A struct{ N int }
	I interface{ Name() string }
}](v T) anon {
	return anon(v)
}

func main() {
	conversions()
	literals()
	constraints()
	elsewhere()
	moves()
	compares()
	fields()
}

func conversions() {
	fmt.Println(a(vec{1, 2}), b[vec](point{3, 4}), c[vec](), d[vec](), e(vec{1, 7}), f[vec]())
	x := temp{[3]int{1, 2, 3}}
	y := g(x)
	y.Cells[0] = 9
	z := h[temp](y)
	z.Cells[1] = 8
	fmt.Println(x, y, z, i(anon2{A: struct{ N int }{4}}))
}
