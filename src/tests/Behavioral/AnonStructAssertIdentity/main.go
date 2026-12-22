// A type assertion to an anonymous struct succeeds only for a value of the identical type: the same fields, in the same
// order, with the same names, types, tags and embedding. The converter writes one C# struct per function for each such
// type, so golib compares the two and copies the fields across.
package main

import (
	"errors"
	"fmt"
)

type celsius float64

type label struct{ s string }

func (l label) String() string { return l.s }

func ints() any     { return struct{ X, Y int }{1, 2} }
func one() any      { return struct{ X int }{7} }
func three() any    { return struct{ X, Y, Z int }{1, 2, 3} }
func anyField() any { return struct{ V any }{"dynamic"} }
func strField() any { return struct{ V string }{"plain"} }
func tagged() any {
	return struct {
		X int `json:"x"`
	}{4}
}
func unexported() any      { return struct{ a, b string }{"p", "q"} }
func named() any           { return struct{ T celsius }{1.5} }
func embedded() any        { return struct{ label }{label{"in"}} }
func fieldNamedLabel() any { return struct{ label label }{label{"field"}} }
func arrays() any          { return struct{ A [2]int }{[2]int{8, 9}} }
func nested() any          { return struct{ In struct{ N int } }{struct{ N int }{5}} }
func funcs() any           { return struct{ F func(int) int }{func(i int) int { return i + 1 }} }
func sendOnly() any        { return struct{ C chan<- int }{make(chan int, 3)} }
func containers() any {
	return struct {
		S []int
		M map[string]int
		P *int
	}{[]int{1}, map[string]int{"k": 2}, new(int)}
}
func embeddedInterface() any {
	return struct {
		error
		N int
	}{errors.New("inner"), 3}
}
func empty() any { return struct{}{} }

func localNamed() any {
	type pair struct{ X, Y int }
	return pair{5, 6}
}

func recovered(f func()) {
	defer func() { fmt.Println("  recovered:", recover() != nil) }()
	f()
}

func main() {
	if v, ok := ints().(struct{ X, Y int }); ok {
		fmt.Println("same", v.X, v.Y)
	}
	_, ok := ints().(struct{ Y, X int })
	fmt.Println("reordered", ok)
	_, ok = one().(struct{ X, Y int })
	fmt.Println("extra field asked", ok)
	_, ok = three().(struct{ X, Y int })
	fmt.Println("field left out", ok)
	_, ok = ints().(struct{ x, y int })
	fmt.Println("other case", ok)
	_, ok = strField().(struct{ V any })
	fmt.Println("string as any", ok)
	_, ok = anyField().(struct{ V string })
	fmt.Println("any as string", ok)
	a, ok := anyField().(struct{ V any })
	fmt.Println("any as any", a.V, ok)
	_, ok = strField().(struct{ V int })
	fmt.Println("string as int", ok)
	_, ok = tagged().(struct{ X int })
	fmt.Println("tag dropped", ok)
	_, ok = one().(struct {
		X int `json:"x"`
	})
	fmt.Println("tag added", ok)
	t, ok := tagged().(struct {
		X int `json:"x"`
	})
	fmt.Println("same tag", t.X, ok)
	u, ok := unexported().(struct{ a, b string })
	fmt.Println("unexported", u.a, u.b, ok)
	_, ok = named().(struct{ T float64 })
	fmt.Println("defined type as its base", ok)
	n, ok := named().(struct{ T celsius })
	fmt.Println("defined type", n.T, ok)
	e, ok := embedded().(struct{ label })
	fmt.Println("embedded", e.s, ok)
	_, ok = fieldNamedLabel().(struct{ label })
	fmt.Println("field as embedded", ok)
	_, ok = embedded().(struct{ label label })
	fmt.Println("embedded as field", ok)
	w, ok := embeddedInterface().(struct {
		error
		N int
	})
	fmt.Println("embedded interface", w.Error(), w.N, ok)
	_, ok = arrays().(struct{ A [3]int })
	fmt.Println("array length", ok)
	held := arrays()
	r, ok := held.(struct{ A [2]int })
	r.A[0]++
	fmt.Println("array", r.A, ok, held)
	in, ok := nested().(struct{ In struct{ N int } })
	fmt.Println("nested", in.In.N, ok)
	_, ok = nested().(struct{ In struct{ M int } })
	fmt.Println("nested other name", ok)
	f, ok := funcs().(struct{ F func(int) int })
	fmt.Println("func", ok, f.F(1))
	_, ok = funcs().(struct{ F func(int) string })
	fmt.Println("func other result", ok)
	_, ok = sendOnly().(struct{ C chan int })
	fmt.Println("channel direction", ok)
	s, ok := sendOnly().(struct{ C chan<- int })
	fmt.Println("channel", cap(s.C), ok)
	c, ok := containers().(struct {
		S []int
		M map[string]int
		P *int
	})
	fmt.Println("containers", c.S, c.M, *c.P, ok)
	_, ok = empty().(struct{})
	fmt.Println("empty", ok)
	_, ok = one().(struct{})
	fmt.Println("one as empty", ok)
	_, ok = empty().(struct{ X int })
	fmt.Println("empty as one", ok)
	_, ok = localNamed().(struct{ X, Y int })
	fmt.Println("local defined type", ok)
	type pair struct{ X, Y int }
	_, ok = ints().(pair)
	fmt.Println("as a local defined type", ok)
	_, ok = localNamed().(pair)
	fmt.Println("as another local defined type", ok)

	for _, x := range []any{ints(), one(), three(), strField(), anyField(), localNamed(), nested(), empty(), arrays()} {
		switch x.(type) {
		case struct{ X, Y int }:
			fmt.Print("no binding, ")
		}
		switch v := x.(type) {
		case struct{ X, Y int }:
			fmt.Println("case X, Y", v.X, v.Y)
		case struct{ X int }:
			fmt.Println("case X", v.X)
		case struct{ V any }:
			fmt.Println("case V any", v.V)
		case struct{ V string }:
			fmt.Println("case V string", v.V)
		case struct{ In struct{ N int } }:
			fmt.Println("case In", v.In.N)
		case pair:
			fmt.Println("case pair")
		case struct{}:
			fmt.Println("case empty")
		case struct{ A [2]int }, struct{ F func(int) int }:
			fmt.Println("case A or F")
		default:
			fmt.Println("default", v)
		}
	}

	recovered(func() { fmt.Println(ints().(struct{ X, Y int }).Y) })
	recovered(func() { fmt.Println(ints().(struct{ Y, X int }).Y) })
	recovered(func() { fmt.Println(one().(struct{ X, Y int }).Y) })
	recovered(func() { fmt.Println(strField().(struct{ V any }).V) })
}
