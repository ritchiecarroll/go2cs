package main

import "fmt"

type Name string

type Box[T any] struct{ v T }

func (b Box[T]) pair() (Name, T)     { return "bo" + "x", b.v }
func (b *Box[T]) ptr() (T, Name, T)  { return b.v, "p" + "tr", b.v }
func tail(label string, xs ...Name)  { fmt.Println(label, len(xs), xs) }
func show(label string, xs ...Name) {
	for _, x := range xs {
		fmt.Print(label, " ", len(x), " ", []byte(x), "; ")
	}
	fmt.Println()
}

func b1() (Name, Name)   { return "\xff" + "\xfe", "\xff" }
func b2() (Name, int)    { return "é" + "日本", 2 }
func b3() (Name, int)    { return "\x00" + "\u00e9" + "\U0001F600", 3 }
func b4() (Name, int)    { return "\"" + "\\" + `"\` + "\n", 4 }
func b5() (Name, int)    { return `a
b` + "c", 5 }
func b6() (Name, int)    { return "" + "", 6 }
func b7() (Name, int)    { return ("a" + ("b" + "c")) + "d", 7 }
func b8() (n Name, k int) {
	n, k = "na"+"med", 8
	return
}
func b9() (Name, int) {
	f := func() (Name, int) { return "in" + "ner", 9 }
	return f()
}
func gen[E ~string](e E) (E, Name)   { return e + "!", "ge" + "n" }
func gen2[E ~string]() (a, b E)      { a, b = "x"+"y", "z"; return }

func d1() {
	a, b := b1()
	show("1", a, b)
	a, _ = b2()
	show("2", a)
	a, _ = b3()
	show("3", a)
	a, _ = b4()
	show("4", a)
	a, _ = b5()
	show("5", a)
	a, k := b6()
	show("6", a)
	fmt.Println(6, k, a == "")
	fmt.Println(b7())
	fmt.Println(b8())
	fmt.Println(b9())
	fmt.Println(gen(Name("g")))
	fmt.Println(gen2[Name]())
	fmt.Println(Box[int]{4}.pair())
	fmt.Println((&Box[string]{"s"}).ptr())
}

func d2() {
	var a, b Name
	a, b = "\xff"+"\xfe", "\xff"
	show("t1", a, b)
	a, b = "é"+"日本", "\u00e9"
	show("t2", a, b)
	a, b = "\x00"+"\u00e9"+"\U0001F600", ""
	show("t3", a, b)
	a, b = `a
b`+"c", "\"" + "\\"
	show("t4", a, b)
	a, b = b, "sw"+"ap"
	show("t5", a, b)
	a, b = b+"x", a+"y"
	show("t6", a, b)
	var one Name
	one = "\xff" + "\xfe"
	show("one", one)
}

func d3() {
	show("v1", "a", "\xff"+"\xfe", "é"+"日本", "")
	show("v2", "", "\x00"+"\u00e9", `r
`+"s")
	show("v3", "\xff"+"\xfe")
	tail("v4", "a"+"b", ("c")+("d"), (("e" + "f")), "")
	func() {
		defer show("v5", "", "\xff"+"\xfe", "x"+"y")
	}()
}

func d4() {
	var a, b Name
	switch a, b = "s"+"w", "t"; a {
	case "s" + "w":
		fmt.Println("sw", a, b)
	default:
		fmt.Println("default", a, b)
	}
	x := []Name{"0", "1"}
	i := 0
	i, x[i] = 1, "i"+"x"
	fmt.Println(i, x)
	p := &struct{ n, m Name }{}
	p.n, p.m = "p"+"n", "p"+"m"
	fmt.Println(*p)
	g := func() { a, b = "cl"+"o", "sure" }
	g()
	fmt.Println(a, b)
	var arr [2]Name
	arr[0], arr[1], a = "0"+"0", "1"+"1", "2"+"2"
	fmt.Println(arr, a)
}

func main() {
	d1()
	d2()
	d3()
	d4()
}
