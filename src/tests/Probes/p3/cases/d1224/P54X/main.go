// Inside a method: the receiver's type parameters named like C# keywords beside labels, fields, literal keys,
// closure parameters, locals and a local type of those names.
package main

import "fmt"

type item struct {
	in, out int
	object  string
}

type q[in any, object comparable] struct {
	in     []in
	object map[object]int
	item
}

func (s *q[in, object]) run(vs []in, k object) (out int) {
in:
	for i, v := range vs {
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue in
			}
			if i == 2 {
				break in
			}
			s.in = append(s.in, v)
			out++
		}
	}
	it := item{in: 1, out: out, object: "o"}
	s.item = it
	s.item.in += s.item.out
	if s.object == nil {
		s.object = map[object]int{}
	}
	s.object[k] = it.in
	f := func(in int, object string) string { return fmt.Sprint(in, object) }
	{
		in := len(vs)
		object := "local"
		m := map[string]int{object: in}
		out += m[object]
		_ = f(in, object)
	}
	type pair struct {
		in     in
		object object
	}
	x := pair{in: vs[0], object: k}
	var zero in
	switch any(zero).(type) {
	case in:
		out += 100
	}
	fmt.Println(f(1, "o"), x.in, x.object, len(s.in), s.object[k], s.item)
	goto object
object:
	return out
}

func (s q[in, object]) in2() ([]in, int) { return s.in, len(s.object) }

func main() {
	s := &q[string, int]{}
	fmt.Println(s.run([]string{"a", "b", "c", "d"}, 7))
	fmt.Println(s.in2())
	t := q[float64, string]{}
	fmt.Println(t.run([]float64{1.5}, "k"), t.in, t.object, t.item.object)
}
