// A function literal in a slice or array of functions, after an element whose parentheses hold a bracket: a call with an
// indexed argument, or a method expression that needs a wrapper. C# reads the elements up to the literal's attribute as
// attributes of a lambda, so such a list keeps the `new` form. A list C# reads correctly keeps the collection form.
package main

import "fmt"

type shape interface {
	Area() int
	Name() string
}

type square struct{ side int }

func (s square) Area() int           { return s.side * s.side }
func (s square) Name() string        { return "square" }
func (s square) Scale(by int) square { return square{s.side * by} }

type table struct{ calls []func(shape) int }

type calc struct{ by []int }

func (c calc) times(i int) func(shape) int {
	return func(s shape) int { return s.Area() * c.by[i] }
}

func times(n int) func(shape) int { return func(s shape) int { return n * s.Area() } }

func double(s shape) int { return 2 * s.Area() }

func apply(s shape, fs ...func(shape) int) (total int) {
	for _, f := range fs {
		total += f(s)
	}
	return total
}

func main() {
	s := square{3}
	calls := []func(shape) int{shape.Area, double}
	fmt.Println(len(calls), calls[0](s), calls[1](s))

	names := []func(shape) string{shape.Name}
	fmt.Println(names[0](s))

	pair := [2]func(shape) int{shape.Area, func(v shape) int { return -v.Area() }}
	fmt.Println(pair[0](s), pair[1](s))

	ns := []int{5, 7}
	afterCall := []func(shape) int{times(ns[0]), func(v shape) int { return v.Area() + 1 }}
	fmt.Println(afterCall[0](s), afterCall[1](s))

	c := calc{ns}
	afterMethod := [...]func(shape) int{double, c.times(ns[0] - 4), func(v shape) int { return v.Area() + 2 }}
	fmt.Println(afterMethod[0](s), afterMethod[1](s), afterMethod[2](s))

	last := []func(shape) int{func(v shape) int { return v.Area() + 3 }, times(ns[1]), shape.Area}
	fmt.Println(last[0](s), last[1](s), last[2](s))

	between := []func(shape) int{double, shape.Area, func(v shape) int { return v.Area() + 4 }}
	fmt.Println(between[0](s), between[1](s), between[2](s))

	fmt.Println(apply(s, []func(shape) int{times(ns[1]), func(v shape) int { return -v.Area() }}...))

	padded := [3]func(shape) int{shape.Area}
	fmt.Println(padded[0](s), padded[2] == nil)

	pointers := []func(*square) int{(*square).Area}
	fmt.Println(pointers[0](&s))

	scales := []func(square, int) square{square.Scale}
	fmt.Println(scales[0](s, 2))

	nested := [][]func(shape) int{{shape.Area}, {double, shape.Area}}
	fmt.Println(nested[0][0](s), nested[1][0](s), nested[1][1](s))

	t := table{calls: []func(shape) int{shape.Area}}
	fmt.Println(t.calls[0](s))

	second := []func(shape) int{double, shape.Area}
	fmt.Println(second[1](s))

	keyed := []func(shape) int{1: shape.Area}
	fmt.Println(keyed[0] == nil, keyed[1](s))

	fmt.Println(apply(s, []func(shape) int{shape.Area, double}...), apply(s, shape.Area))

	m := map[string][]func(shape) int{"area": {shape.Area}}
	fmt.Println(m["area"][0](s))
}
