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
	generics()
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
	private()
}

// Exported fields of unexported structs, here and in the next file: no public member names their types, so each is one
// internal type.
type rawA struct {
	Security []map[string]struct {
		List []string
		Pad  bool
	}
	I interface{ Total() int }
	K func(struct{ Kin int }) struct{ Kout int }
	L struct{ Low struct{ Deep int } }
}

type total int

func (t total) Total() int { return int(t) }

func private() {
	a := rawA{I: total(4), K: func(x struct{ Kin int }) struct{ Kout int } { return struct{ Kout int }{x.Kin * 2} }}
	a.Security = encode("k", "v")
	a.L.Low.Deep = 7
	b := rawB{a.Security, a.I, a.K, a.L}
	b.L.Low.Deep++
	fmt.Println(a.Security, a.L, b.Security[0]["k"].List, b.I.Total(), b.K(struct{ Kin int }{3}), b.L)

	// The struct Shown embeds is unexported, and its fields and methods are Shown's: their types are public.
	n := Shown{base: base{Info: early.Info, Row: early.Row}}
	n.Info.Size = 5
	fmt.Println(n.Info, n.Row.Total(), n.Stat(), n.Info == early.Info)
}

var early = struct {
	Info struct{ Size int }
	Row  interface{ Total() int }
	F    func() struct{ Stat int }
}{Row: total(6)}
