package main

import (
	"fmt"

	"example.com/js1/lib"
)

type Name string

type Runes []rune

const pre = "x/"

const typed Name = "t/"

type rec struct {
	N Name
	K lib.Key
}

func f(n Name) string { return "<" + string(n) + ">" }

func (n Name) add(o Name) Name { return n + o }

func two(a int, n Name) string { return fmt.Sprint(a, n) }

func vf(ns ...Name) int { return len(ns) }

func ret() Name { return pre + "ret" }

func ret2() (Name, error) { return pre + "ret2", nil }

func gen[T ~string](t T) string { return string(t) }

func main() {
	fmt.Println(f("a" + "b"))
	fmt.Println(f(pre + "b"))
	fmt.Println(f(typed + "b"))
	fmt.Println(f(("p")))
	fmt.Println(two(1, "a"+"c"), two(2, pre+"c"))
	fmt.Println(vf("a"+"b", pre+"c", "d"))
	fmt.Println(Name("q").add("a" + "b"))
	fmt.Println(Name("q").add(pre + "b"))
	fmt.Println(lib.Label("l" + "m"))
	fmt.Println(lib.Label(lib.Prefix + "m"))
	fmt.Println(lib.Labels("l"+"m", lib.Prefix+"n"))
	fmt.Println(lib.Key("k").With(lib.Prefix + "w"))
	fmt.Println(ret())
	fmt.Println(ret2())
	r := rec{N: pre + "n", K: lib.Prefix + "k"}
	r.N = pre + "set"
	fmt.Println(r, r.N == pre+"set")
	var v Name = "a" + "v"
	n, m := Name("a"+"b"), Name(pre+"c")
	fmt.Println(v, n, m)
	mm := map[Name]lib.Key{pre + "k": lib.Prefix + "v", "a" + "b": "c" + "d"}
	fmt.Println(len(mm), mm[pre+"k"], mm["a"+"b"])
	s := []Name{pre + "0", "a" + "1"}
	s = append(s, pre+"2", "b"+"3")
	fmt.Println(s, len(s))
	g := Name.add
	h := n.add
	fmt.Println(g("a"+"b", pre+"c"), h("a"+"d"), h(pre+"e"))
	fmt.Println(gen(Name("a"+"b")), gen[Name]("a"+"b"), gen[Name](pre+"c"))
	fmt.Println(len(Runes("a"+"b")), len(Runes(pre+"b")), len([]rune("a"+"b")), len(lib.Runes("a"+"b")))
	switch v {
	case "a" + "v", pre + "z":
		fmt.Println("case")
	}
	c := make(chan Name, 2)
	c <- "a" + "c"
	c <- pre + "d"
	fmt.Println(<-c, <-c)
	fn := func(n Name) Name { return "a" + n }
	fmt.Println(fn("a"+"b"), fn(pre+"b"))
	var x, y Name
	x, y = "a"+"b", pre+"c"
	fmt.Println(x, y)
	if v > "a"+"a" {
		fmt.Println("greater")
	}
	func() {
		defer fmt.Println(f("d" + "e"))
		defer func(n Name) { fmt.Println(n) }("f" + "g")
	}()
}
