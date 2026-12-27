// Joined string literals in every position of a defined string type: a result among several, a tuple assignment, a later
// variadic argument, an argument of a func literal called in place.
package main

import "fmt"

type name string

type list []name

type other = name

func f() (name, string, any, error) { return "a" + ("b" + "c"), "d" + "e", "f" + "g", nil }
func g() (other, name)              { return ("a" + "b"), "" + "x" }
func h() (n name, ok bool)          { return "\xff" + "a", true }
func count(a int, s ...name) int    { return len(s) + len(s[len(s)-1]) }
func gen[T ~string](x int) (T, int) { return "a" + "b", x }
func fn() func() (int, name)        { return func() (int, name) { return 2, "in" + "ner" } }

type rec struct {
	n int
	s name
}

const pre = "p"

func one() name                  { return "a" + "b" }
func two() (int, name)           { return 1, "a" + "b" }
func named() (n int, s name)     { n, s = 3, "c"+"d"; return n, "e" + "f" }
func three() (name, name, error) { return "a" + "b", pre + "c", nil }
func take(v ...name)             { fmt.Println(len(v), v) }
func arg(s name)                 { fmt.Println(s) }
func mixed(n int, v ...name)     { fmt.Println(n, v) }

type keeper struct{ n int }

func (k keeper) all(v ...name) int  { return k.n + len(v) }
func (k *keeper) ptr(v ...name) int { return k.n + len(v) }

type taker interface{ all(v ...name) int }

func same[T ~string](v ...T) int { return len(v) }

// The empty literal among the values of a variadic parameter.
func empties() {
	take("x", "")
	take("", "x")
	take("", "", "a"+"b", (""))
	mixed(1, "x", "")
	k := keeper{3}
	var t taker = k
	f, g := take, keeper.all
	f("x", "", "a"+"b")
	fmt.Println(k.all("x", ""), k.ptr("x", "", "a"+"b"), t.all("x", "a"+"b", ""), g(k, "x", ""))
	fmt.Println(same(name("x"), "", "a"+"b"), same[name]("x", "", "a"+"b"))
	defer take("last", "", "a"+"b")
}

func positions() {
	fmt.Println(one())
	fmt.Println(two())
	fmt.Println(named())
	fmt.Println(three())
	var s, t name
	s = "a" + "b"
	s, t = "a"+"b", "c"
	fmt.Println(s, t)
	var u, v name = "x" + "y", "z"
	fmt.Println(u, v)
	take("a" + "b")
	take("x", "a"+"b")
	mixed(1, "q", "r"+"s", pre+"t")
	arg("m" + "n")
	func(p name, q int, r name) { fmt.Println(p, q, len(r)) }("a"+("b"+"c"), 2, "")
	r := rec{1, "a" + "b"}
	r2 := rec{s: "c" + "d"}
	m := map[name]name{"k" + "1": "v" + "1"}
	m["k"+"2"] = "v" + "2"
	fmt.Println(r, r2, m, m["k"+"1"])
	c := make(chan name, 1)
	c <- "a" + "b"
	fmt.Println(<-c, s == "a"+"b", s+("c"+"d"))
	arr := [2]name{1: "a" + "b"}
	arr[0], r.s = "x"+"y", "w"+"z"
	fmt.Println(arr, r)
	switch s {
	case "a" + "b":
		fmt.Println("case")
	}
	var boxed any = name("a" + "b")
	fmt.Printf("%T\n", boxed)
}

func main() {
	positions()
	a, b, c, d := f()
	fmt.Println(a, b, c, d)
	fmt.Println(g())
	x, ok := h()
	fmt.Println(len(x), ok)
	fmt.Println(count(1, "a", "b"+"c", `raw`+"q"))
	fmt.Println(gen[name](1))
	fmt.Println(fn()())
	l := append(list{"a"}, "b"+"c", "d"+"e")
	fmt.Println(l, len(l))
	m := map[string]name{}
	m["a"], m["b"] = "x"+"y", "z"
	fmt.Println(m)
	for i, s := 0, name("q"+"r"); i < 1; i, s = i+1, "s"+"t" {
		fmt.Println(i, s)
	}
	var e, w any
	e, w = "a"+"b", name("c"+"d")
	fmt.Printf("%T %T\n", e, w)
	if n, s := 1, name("a"+"b"); s == "a"+"b" && n == 1 {
		fmt.Println("if")
	}
	func(p ...name) { fmt.Println(p) }("a"+"b", "c")
	empties()
}
