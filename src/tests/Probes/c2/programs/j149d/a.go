package main

import "fmt"

type mile int

var gan struct {
	M mile
	n int
}

var iface interface {
	Len() mile
	name() string
}

var opt = map[string]struct{ On bool }{"a": {true}}

type box struct {
	v interface{ Close() struct{ Err string } }
}

func (m mile) Len() mile    { return m }
func (m mile) name() string { return "mile" }

type closer struct{}

func (closer) Close() struct{ Err string } { return struct{ Err string }{"none"} }

func call(x struct{ A, B int }) int { return x.A + x.B }

func inner() int { return call(struct{ A, B int }{1, 2}) }

func main() {
	gan.M = 4
	w := Wan{In: gan}
	w.As = append(w.As, w.In)
	fmt.Println(w, w.Get(), w.Ptr().M, inner())
	iface = mile(3)
	fmt.Println(Measure(iface), Opts(opt), Pair.A)
	b := box{closer{}}
	fmt.Println(Shut(b.v), Do(func(x struct{ A, B int }) int { return x.B }))
	var g Gen[int]
	g.Rows = append(g.Rows, struct{ K int }{5})
	fmt.Println(g, hidden{in: struct{ K int }{6}}, Alias{Z: 1})
	fmt.Printf("%T %T\n", gan, w.As)
	fmt.Println(any(gan) == any(w.In), any(w.Get()) == any(gan))
}
