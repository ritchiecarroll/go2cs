package main

import (
	"fmt"
	"html/template"
)

type Str string
type Runes []rune
type T struct {
	S Str
	N int
}

func (t T) M(s Str)               { fmt.Println("M", s) }
func (t *T) P(a int, s Str)       { fmt.Println("P", a, s) }
func (t T) V(s ...Str)            { fmt.Println("V", len(s), s) }
func f(s Str)                     { fmt.Println("f", s) }
func g(a, b Str)                  { fmt.Println("g", a, b) }
func v(p string, s ...Str)        { fmt.Println("v", p, len(s), s) }
func gen[S ~string](s S)          { fmt.Printf("gen %T %v\n", s, s) }
func two() (int, Str)             { return 1, "a" + "b" }
func three() (s Str, err error)   { return "a" + "b", nil }
func one() Str                    { return "a" + "b" }
func html(h template.HTML) string { return string(h) }

type I interface{ M(Str) }

const pre = "pre-"

func main() {
	f("a" + "b")
	f("a" + "b" + "c")
	f(pre + "x")
	f("(" + pre + ")")
	f(("a" + "b"))
	f(("lit"))
	f("a" + `raw`)
	g("a"+"b", "c")
	g("c", "a"+"b")
	v("p", "a"+"b", "c"+"d")
	v("p"+"q", "", "c")
	t := T{S: "a" + "b"}
	t.M("a" + "b")
	t.P(1, "a"+"b")
	t.V("a"+"b", "c", "d"+"e")
	T.M(t, "a"+"b")
	h := t.M
	h("a" + "b")
	var i I = t
	i.M("a" + "b")
	fn := func(s Str) { fmt.Println("fn", s) }
	fn("a" + "b")
	func(s Str, r ...Str) { fmt.Println("lit", s, r) }("a"+"b", "c"+"d")
	fmt.Println(two())
	fmt.Println(three())
	fmt.Println(one())
	fmt.Println(html("<b>" + "x" + "</b>"))
	var a, b Str = "a" + "b", "c"
	a, b = "x"+"y", "z"
	n, c := 1, Str("a"+"b")
	n, c = 2, "q"+"r"
	t.S, t.N = "s"+"t", 5
	fmt.Println(a, b, n, c, t)
	m := map[Str]Str{"k" + "1": "v" + "1"}
	m["k"+"2"] = "v" + "2"
	fmt.Println(m["k"+"1"], len(m), a == "x"+"y")
	switch a {
	case "x" + "y":
		fmt.Println("case")
	}
	s := []Str{"a" + "b", "c"}
	s = append(s, "d"+"e", "f")
	fmt.Println(s, [2]Str{"a" + "b"})
	ch := make(chan Str, 1)
	ch <- "a" + "b"
	fmt.Println(<-ch, a+"!"+"?")
	gen(Str("a" + "b"))
	gen[Str]("a" + "b")
}
