package main

import (
	"fmt"

	"P3JA/lib"
)

type Name string
type Path Name
type Alias = Name

type T struct{}

func (T) add(xs ...Name) int { return len(xs) }

type adder interface{ add(xs ...Name) int }

func tail(label string, names ...Name) { fmt.Println(label, len(names), names) }
func only(names ...Name)               { fmt.Println("only", len(names), names) }
func gtail[E ~string](xs ...E)         { fmt.Println("g", len(xs), xs) }
func anys(xs ...any)                   { fmt.Println(append([]any{"anys"}, xs...)...) }
func strs(xs ...string)                { fmt.Println("strs", len(xs), xs) }
func paths(xs ...Path)                 { fmt.Println("paths", len(xs), xs) }
func aliases(xs ...Alias)              { fmt.Println("aliases", len(xs), xs) }
func send(ch chan []Name, xs ...Name)  { ch <- xs }

func two() (Name, Name)                 { return "a" + "b", "" }
func three() (n Name, s string, p Path) { return "n" + "1", "s" + "1", "p" + "1" }
func mixed() (any, Name, error)         { return "a" + "b", "c" + "d", nil }
func gen[V any](v V) (V, Name)          { return v, "g" + "n" }
func al() (Alias, int)                  { return ("a" + "l"), 1 }

func c1() {
	func() {
		defer tail("d1", "a"+"b", "c"+"d", "")
		defer only("", "x"+"y")
		defer only("e"+"f")
	}()
	ch := make(chan []Name)
	go send(ch, "a"+"b", "c"+"d", "")
	fmt.Println(1, <-ch)
	go send(ch, "", "g"+"o")
	fmt.Println(1, <-ch)
}

func c2() {
	var a, b Name
	_, a = "x"+"y", "z"+"w"
	b, _ = "p"+"q", 1
	fmt.Println(2, a, b)
}

func c3() {
	var a, b Name
	var s string
	var i any
	var p Path
	var l Alias
	s, a = "s"+"1", "a"+"1"
	i, b = "i"+"1", "b"+"1"
	p, l = "p"+"1", "l"+"1"
	fmt.Println(3, s, a, i, b, p, l, fmt.Sprintf("%T %T %T", i, p, l))
}

func c4() {
	var a Name
	var s string
	ptr := &a
	*ptr, s = "via"+"ptr", "s"+"2"
	names := []Name{"", ""}
	names[0], names[1] = "n"+"0", ""+"n1"
	arr := [2]Name{}
	arr[0], arr[1] = "r"+"0", ("r" + "1")
	fmt.Println(4, a, s, names, arr)
}

func c5() {
	x, y := Name("x"), 0
	x, y = "x"+"2", 7
	x, z := "x"+"3", "z"+"3"
	var w Name
	w, v := "w"+"1", Name("v"+"1")
	fmt.Println(5, x, y, z, w, v)
}

func c6() {
	fmt.Println(two())
	fmt.Println(three())
	fmt.Println(mixed())
	fmt.Println(gen(1))
	fmt.Println(al())
	f := func() (Name, error) { return "l" + "it", nil }
	fmt.Println(f())
	g := func() (n Name, ok bool) {
		defer func() { n += "!" }()
		return "de" + "fer", true
	}
	fmt.Println(g())
}

func c7() {
	only()
	only("")
	only("a" + "b")
	only("", "")
	tail("t", "", "a"+"b", "c")
}

func c8() {
	gtail[Name]("a", "b"+"c", "")
	gtail(Name("a"), "b"+"c", "")
	anys("a"+"b", "", 1)
	strs("a"+"b", "", "c"+"d")
}

func c9() {
	paths("p"+"1", "", "q"+"2")
	aliases("a"+"b", "", "c"+"d")
}

func c10() {
	var t T
	fmt.Println(10, t.add("a"+"b", "", "c"+"d"), T.add(t, "", "x"+"y"), adder(t).add("1"+"2", ""))
	fn := tail
	fn("fn", "a"+"b", "")
	var fv func(...Name) = only
	fv("", "v"+"w")
}

func c11() {
	lib.Tail("lib", "a"+"b", "", "c"+"d")
	n, err := lib.Two()
	a, s, e := lib.Three()
	fmt.Println(11, n, err, a == "", s, e)
	var ln lib.Name
	var m Name
	ln, m = "l"+"n", "m"+"n"
	fmt.Println(11, ln, m)
}

func c12() {
	const pre = "pre-"
	tail("c", pre+"x", "y"+pre, Name("t")+"u", "")
	tail("sp", []Name{"a" + "b", ""}...)
	tail("raw", `r`+"s", ``, "\t"+"\n")
}

func c13() {
	m := map[Name][]Name{}
	m["k"+"1"], m["k2"] = []Name{"a" + "b"}, nil
	var a, b, c Name
	a, b, c = "1"+"2", b+"3", "4"+"5"+"6"
	if a, b = "if"+"1", "if"+"2"; a != b {
		fmt.Println(13, len(m), a, b, c)
	}
	for a, b = "f"+"1", "f"+"2"; a != "stop"; a, b = "st"+"op", "b"+"2" {
		fmt.Println(13, a, b)
	}
	fmt.Println(13, a, b)
}

func main() {
	c1()
	c2()
	c3()
	c4()
	c5()
	c6()
	c7()
	c8()
	c9()
	c10()
	c11()
	c12()
	c13()
}
