// One unnamed type of an unexported variable, or of a call inside a function, and of an exported declaration that the
// package reaches later, in this file and in the next one.
package main

import "fmt"

var van struct {
	A [2]int
	N int
}

func getvan() struct {
	A [2]int
	N int
} {
	return van
}

type Van struct {
	In struct {
		A [2]int
		N int
	}
	As [2]struct {
		A [2]int
		N int
	}
}

func (w Van) Get() struct {
	A [2]int
	N int
} {
	return w.In
}

func arrays() {
	var w Van
	w.In = getvan()
	w.As[1] = w.In
	fmt.Println(w, w.Get())
}

type Pt struct{ X, Y int }

func show(label string, x Pt) { fmt.Println(label, x) }

func lit() { show("a", struct{ X, Y int }{1, 2}) }

var pkgv Pt = struct{ X, Y int }{5, 6}

type User interface {
	use(struct{ X, Y int }) struct{ X, Y int }
}

type H struct{ f struct{ X, Y int } }

func (H) use(x struct{ X, Y int }) struct{ X, Y int } { return x }

func methods() {
	lit()
	var u User = H{}
	fmt.Println(u.use(Pt{3, 4}), pkgv)
}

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

// One type spelled in two ways: Spell writes byte and any.
var spelled = struct {
	B uint8
	A interface{}
}{7, "s"}

type closer struct{}

func (closer) Close() struct{ Err string } { return struct{ Err string }{"none"} }

func call(x struct{ A, B int }) int { return x.A + x.B }

func inner() int { return call(struct{ A, B int }{1, 2}) }

func main() {
	arrays()
	methods()
	gan.M = 4
	w := Wan{In: gan}
	w.As = append(w.As, w.In)
	fmt.Println(w, w.Get(), w.Ptr().M, inner())
	iface = mile(3)
	fmt.Println(Measure(iface), Opts(opt), Pair.A)
	b := box{closer{}}
	fmt.Println(Shut(b.v), Do(func(x struct{ A, B int }) int { return x.B }))
	fmt.Println(Spell(spelled))
	var g Gen[int]
	g.Rows = append(g.Rows, struct{ K int }{5})
	fmt.Println(g, hidden{in: struct{ K int }{6}}, Alias{Z: 1})
	fmt.Printf("%T %T\n", gan, w.As)
	fmt.Println(any(gan) == any(w.In), any(w.Get()) == any(gan))
}
