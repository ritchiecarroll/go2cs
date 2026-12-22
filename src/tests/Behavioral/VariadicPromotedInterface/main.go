// A type gets a variadic method from an interface embedded in a type it embeds. The call lists the elements, none, or a
// slice with `...`, through a value, a pointer, a method value and an interface, as for a method of its own.
package main

import (
	"fmt"

	"VariadicPromotedInterface/logs"
)

type Adder interface {
	Add(xs ...int) int
	Join(sep string, parts ...string) string
}

type sum struct{ start int }

func (s sum) Add(xs ...int) int {
	for _, x := range xs {
		s.start += x
	}
	return s.start
}

func (s sum) Join(sep string, parts ...string) string {
	return fmt.Sprintf("%d%s%q", len(parts), sep, parts)
}

type base struct {
	Adder
	id int
}

type account struct {
	base
	owner string
}

type linked struct{ *base }

type deep struct{ account }

func (a *account) total() int { return a.Add(1, 2) + a.Add() }

type out struct{ prefix string }

func (o out) Logf(format string, args ...any) { fmt.Printf(o.prefix+format+"\n", args...) }
func (o out) Count(names ...string) int       { return len(names) }

type server struct {
	logs.Base
	port int
}

type proxy struct{ *server }

func (s *server) start() {
	s.Logf("listening on %d, id %d", s.port, s.ID)
	s.Logf("ready")
}

func main() {
	b := base{sum{100}, 1}
	fmt.Println(b.Add(1), b.Add(), b.Join("-", "x", "y"))

	a := account{b, "ann"}
	fmt.Println(a.Add(1, 2, 3), a.Add(), a.Add([]int{4, 5}...), a.total())
	fmt.Println(a.Join("+"), a.Join("+", "p", "q"))

	p := &account{b, "bob"}
	fmt.Println(p.Add(7), p.Add(), p.Join("/", "z"))

	l := linked{&b}
	fmt.Println(l.Add(8, 9), (&l).Add())

	d := &deep{a}
	fmt.Println(d.Add(1, 1), d.Join(",", []string{"s", "t"}...))

	add := d.Add
	fmt.Println(add(5, 6), add())

	var i Adder = a
	fmt.Println(i.Add(2, 2), i.Join(";"))

	s := &server{logs.Base{Logger: out{"[srv] "}, ID: 7}, 80}
	s.start()
	s.Logf("%v %v", []any{1, "two"}...)
	fmt.Println(s.Count("a", "b"), s.Count())

	x := proxy{s}
	x.Logf("proxy %s", "on")
	fmt.Println(x.Count("a"))
}
