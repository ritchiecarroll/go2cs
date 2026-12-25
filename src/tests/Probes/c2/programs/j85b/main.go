package main

import "fmt"

type name string

type list []name

type other = name

func f() (name, string, any, error) { return "a" + "b" + "c", "d" + "e", "f" + "g", nil }
func g() (other, name)              { return ("a" + "b"), "" + "x" }
func h() (n name, ok bool)          { return "\xff" + "a", true }
func v(a int, s ...name) int        { return len(s) + len(s[len(s)-1]) }
func gen[T ~string](x int) (T, int) { return "a" + "b", x }
func fn() func() (int, name)        { return func() (int, name) { return 2, "in" + "ner" } }

func main() {
	a, b, c, d := f()
	fmt.Println(a, b, c, d)
	fmt.Println(g())
	x, ok := h()
	fmt.Println(len(x), ok)
	fmt.Println(v(1, "a", "b"+"c", `raw`+"q"))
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
}
