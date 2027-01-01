package main

import "fmt"

type S struct {
	N int
	A [2]int
}
type Plain struct{ N int }

func (s *S) Snap() interface{} { return interface{}(*s) }

func keep(vs []interface{}, v [2]int) []interface{} { return append(vs, interface{}(v)) }

func main() {
	s := &S{1, [2]int{2, 3}}
	old := s.Snap()
	s.A[0], s.N = 100, 9
	fmt.Println("snapshot", old, *s)

	x := [2]int{1, 2}
	vs := keep(nil, x)
	x[0] = 100
	fmt.Println("parameter", vs)

	rows := [][2]int{{1, 2}, {3, 4}}
	var out []interface{}
	for i := range rows {
		out = append(out, interface{}(rows[i]))
	}
	rows[0][0] = 100
	fmt.Println("element", out)

	m := map[string]interface{}{"p": interface{}(s.A)}
	s.A[1] = 200
	fmt.Println("field", m)

	p := Plain{1}
	q := interface{}(p)
	p.N = 2
	fmt.Println("struct without an array", q)

	h := map[interface{}]string{interface{}(x): "x"}
	x[1] = 7
	fmt.Println("key", h[[2]int{100, 2}], h)

	y := interface{}(x).([2]int)
	y[0] = -1
	fmt.Println("round trip", x, y)
}
