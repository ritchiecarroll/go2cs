// gen4 writes a Go program about evaluation order: every operand is a call that records its name,
// so each unit prints the order Go ran them in, and the result.
// usage: gen4 [skipfile] > main.go ; skipfile holds one unit id per line to leave out.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type unit struct{ label, body string }

var units = []unit{
	// index and element stores
	{"index store", "a := make([]int, 4)\na[f(\"i\", 1)] = f(\"v\", 5)\nshow(@, L, a)"},
	{"index store through a call", "a := make([]int, 4)\nsl(\"s\", a)[f(\"i\", 1)] = f(\"v\", 5)\nshow(@, L, a)"},
	{"two index stores", "a := make([]int, 4)\na[f(\"i\", 0)], a[f(\"j\", 1)] = f(\"x\", 1), f(\"y\", 2)\nshow(@, L, a)"},
	{"index store out of range", "a := make([]int, 2)\na[f(\"i\", 5)] = f(\"v\", 1)\nshow(@, L, a)"},
	{"nested index store", "g := [][]int{{0, 0}, {0, 0}}\ng[f(\"i\", 1)][f(\"j\", 0)] = f(\"v\", 7)\nshow(@, L, g)"},
	{"index of index", "a := []int{1, 0, 2}\nb := []int{10, 20, 30}\nshow(@, L, b[a[f(\"i\", 2)]], b[f(\"j\", 0)]+b[f(\"k\", 1)])"},
	{"slice bounds", "a := []int{0, 1, 2, 3, 4, 5}\nshow(@, L, sl(\"s\", a)[f(\"lo\", 1):f(\"hi\", 3):f(\"max\", 5)], sl(\"t\", a)[f(\"a\", 2):f(\"b\", 4)])"},
	// maps
	{"map store", "m := map[string]int{}\nm[k(\"a\")] = f(\"v\", 1)\nshow(@, L, m)"},
	{"map store through a call", "m := map[string]int{}\nmp(\"m\", m)[k(\"a\")] = f(\"v\", 1)\nshow(@, L, m)"},
	{"nil map store", "var m map[string]int\nm[k(\"a\")] = f(\"v\", 1)\nshow(@, L, m)"},
	{"map of maps store", "m := map[string]map[string]int{\"a\": {}}\nm[k(\"a\")][k(\"b\")] = f(\"v\", 3)\nshow(@, L, m)"},
	{"map of maps op-assign", "m := map[string]map[string]int{\"a\": {\"b\": 1}}\nm[k(\"a\")][k(\"b\")] += f(\"v\", 3)\nm[k(\"a\")][k(\"b\")]++\nm[k(\"a\")][k(\"c\")] -= f(\"w\", 2)\nshow(@, L, m)"},
	{"map of slices op-assign", "m := map[string][]int{\"a\": {1, 2}}\nm[k(\"a\")][f(\"i\", 1)] *= f(\"v\", 3)\nm[k(\"a\")][f(\"j\", 0)] <<= f(\"w\", 2)\nshow(@, L, m)"},
	{"map op-assign", "m := map[string]int{}\nm[k(\"a\")] += f(\"v\", 2)\nm[k(\"a\")]++\nm[k(\"b\")] |= f(\"w\", 4)\nshow(@, L, m)"},
	{"map of structs with arrays", "type t struct{ arr [2]int }\nm := map[string]*t{\"a\": {}}\nm[k(\"a\")].arr[f(\"i\", 1)] += f(\"v\", 2)\nshow(@, L, *m[\"a\"])"},
	{"map read comma ok", "m := map[string]int{\"a\": 1}\nv, ok := mp(\"m\", m)[k(\"a\")]\nw, ok2 := mp(\"n\", m)[k(\"z\")]\nshow(@, L, v, ok, w, ok2)"},
	{"map key is a call result of calls", "m := map[int]string{}\nm[f(\"a\", 1)+f(\"b\", 2)] = s(\"v\")\nm[g2(f(\"c\", 1), f(\"d\", 2))] += s(\"w\")\nshow(@, L, m)"},
	{"delete and len", "m := map[string]int{\"a\": 1, \"b\": 2}\ndelete(mp(\"m\", m), k(\"a\"))\nshow(@, L, len(mp(\"n\", m)), m)"},
	// op-assign on other places
	{"slice op-assign", "a := []int{1, 2, 3}\na[f(\"i\", 1)] += f(\"v\", 5)\na[f(\"j\", 2)]++\nsl(\"s\", a)[f(\"k\", 0)] -= f(\"w\", 1)\nshow(@, L, a)"},
	{"array of arrays shift-assign", "var g [2][2]int\ng[1][0] = 1\ng[f(\"i\", 1)][f(\"j\", 0)] <<= f(\"n\", 3)\nshow(@, L, g)"},
	{"pointer op-assign", "x := 1\n*ptr(\"p\", &x) += f(\"v\", 2)\n*ptr(\"q\", &x) *= f(\"w\", 5)\n(*ptr(\"r\", &x))++\nshow(@, L, x)"},
	{"field op-assign through a call", "t := &T{a: 1}\ntp(\"t\", t).a += f(\"v\", 2)\ntp(\"u\", t).arr[f(\"i\", 1)] |= f(\"w\", 6)\ntp(\"x\", t).b += s(\"y\")\nshow(@, L, *t)"},
	{"op-assign with a call on both sides", "a := []int{1, 2, 3}\na[f(\"i\", 0)] += a[f(\"j\", 1)] * f(\"v\", 2)\nshow(@, L, a)"},
	{"op-assign out of range", "a := []int{1}\na[f(\"i\", 3)] += f(\"v\", 1)\nshow(@, L, a)"},
	{"string op-assign", "x := \"a\"\nxs := []string{\"p\", \"q\"}\nx += s(\"b\") + s(\"c\")\nxs[f(\"i\", 1)] += s(\"d\")\nshow(@, L, x, xs)"},
	// argument lists
	{"arguments", "show(@, L, g3(f(\"a\", 1), f(\"b\", 2), f(\"c\", 3)))"},
	{"nested arguments", "show(@, L, g3(f(\"a\", 1), g2(f(\"b\", 2), f(\"c\", 3)), f(\"d\", 4)))"},
	{"function value then arguments", "show(@, L, pickf(\"fn\")(f(\"a\", 1), f(\"b\", 2)))"},
	{"receiver then arguments", "show(@, L, tp(\"r\", &T{a: 1}).add(f(\"a\", 2)), mk(\"v\").get(f(\"b\", 3)))"},
	{"chained methods", "show(@, L, tp(\"r\", &T{}).chain(f(\"a\", 1)).chain(f(\"b\", 2)).chain(f(\"c\", 3)).a)"},
	{"variadic arguments", "show(@, L, sum(f(\"a\", 1), f(\"b\", 2), f(\"c\", 3)), sum(sl(\"s\", []int{1, 2})...), sum())"},
	{"arguments and an index", "a := []int{5, 6, 7}\nshow(@, L, g2(a[f(\"i\", 1)], f(\"b\", 2)), g2(f(\"c\", 1), sl(\"s\", a)[f(\"j\", 2)]))"},
	{"result spread into arguments", "show(@, L, g2(pair(\"p\")))"},
	{"method value binds first", "h := tp(\"r\", &T{a: 1}).add\nf(\"between\", 0)\nshow(@, L, h(f(\"a\", 2)))"},
	{"method expression", "show(@, L, (*T).add(tp(\"r\", &T{a: 1}), f(\"a\", 2)), T.get(mk(\"v\"), f(\"b\", 1)))"},
	{"closure call", "show(@, L, func(x, y int) int { return f(\"body\", x-y) }(f(\"a\", 5), f(\"b\", 2)))"},
	{"interface method", "var i adder = tp(\"r\", &T{a: 1})\nshow(@, L, i.add(f(\"a\", 2)), ad(\"i\", i).add(f(\"b\", 3)))"},
	{"generic call", "show(@, L, pickT(f(\"a\", 1), f(\"b\", 2)), pickT(s(\"c\"), s(\"d\")))"},
	{"builtins", "a := make([]int, f(\"len\", 1), f(\"cap\", 4))\na = append(sl(\"s\", a), f(\"x\", 1), f(\"y\", 2))\nn := copy(sl(\"dst\", a), sl(\"src\", []int{9}))\nshow(@, L, a, n, len(sl(\"l\", a)), cap(sl(\"c\", a)), min(f(\"m1\", 3), f(\"m2\", 1)), max(f(\"m3\", 3), f(\"m4\", 1)))"},
	{"conversions and assertions", "var i any = 5\nshow(@, L, int64(f(\"a\", 1))+int64(f(\"b\", 2)), an(\"i\", i).(int)+f(\"c\", 1), float64(f(\"d\", 1))/float64(f(\"e\", 2)))"},
	{"fmt arguments", "show(@, L, fmt.Sprint(f(\"a\", 1), s(\"b\"), f(\"c\", 3)), fmt.Sprintf(s(\"%d-%d\"), f(\"d\", 1), f(\"e\", 2)))"},
	// composite literals
	{"slice literal", "show(@, L, []int{f(\"a\", 1), f(\"b\", 2), f(\"c\", 3)})"},
	{"indexed slice literal", "show(@, L, []int{2: f(\"a\", 1), 0: f(\"b\", 2), f(\"c\", 3)})"},
	{"array literal", "show(@, L, [3]int{f(\"a\", 1), f(\"b\", 2)}, [...]string{s(\"c\"), s(\"d\")})"},
	{"map literal", "show(@, L, len(map[string]int{k(\"a\"): f(\"x\", 1), k(\"b\"): f(\"y\", 2)}))"},
	{"struct literal in field order", "show(@, L, T{a: f(\"a\", 1), b: s(\"b\"), arr: [2]int{f(\"c\", 2), f(\"d\", 3)}})"},
	{"struct literal out of field order", "show(@, L, T{arr: [2]int{f(\"c\", 2), f(\"d\", 3)}, b: s(\"b\"), a: f(\"a\", 1)})"},
	{"struct literal with some fields", "show(@, L, T{b: s(\"b\"), a: f(\"a\", 1)}, &T{arr: [2]int{1: f(\"c\", 2)}, a: f(\"d\", 1)})"},
	{"positional struct literal", "show(@, L, T{f(\"a\", 1), s(\"b\"), [2]int{f(\"c\", 2), f(\"d\", 3)}})"},
	{"nested literals", "show(@, L, []T{{a: f(\"a\", 1)}, {b: s(\"b\"), a: f(\"c\", 2)}}, map[string]T{k(\"k\"): {b: s(\"d\"), a: f(\"e\", 3)}})"},
	{"literal of pointers", "ps := []*T{{b: s(\"b\"), a: f(\"a\", 1)}, {a: f(\"c\", 2)}}\nshow(@, L, *ps[0], *ps[1])"},
	{"struct literal with embedded", "show(@, L, Outer{n: f(\"n\", 1), T: T{b: s(\"b\"), a: f(\"a\", 2)}})"},
	{"anonymous struct literal", "show(@, L, struct {\nx, y int\nz    string\n}{z: s(\"z\"), y: f(\"y\", 2), x: f(\"x\", 1)})"},
	{"generic struct literal", "show(@, L, PairOf[int, string]{second: s(\"b\"), first: f(\"a\", 1)})"},
	// sends, receives, select
	{"send", "c := make(chan int, 2)\nch(\"c\", c) <- f(\"v\", 1)\nch(\"d\", c) <- f(\"w\", 2)\nshow(@, L, <-c, <-c)"},
	{"receive operands", "c := make(chan int, 2)\nc <- 1\nc <- 2\nshow(@, L, <-ch(\"c\", c)+f(\"a\", 10), g2(<-ch(\"d\", c), f(\"b\", 1)))"},
	{"select evaluates every case once", "c1 := make(chan int, 1)\nc2 := make(chan int, 1)\nc2 <- 4\nvar got int\nselect {\ncase ch(\"c1\", nil) <- f(\"v1\", 1):\ncase got = <-ch(\"c2\", c2):\ncase ch(\"c3\", nil) <- f(\"v3\", 3):\n}\n_ = c1\nshow(@, L, got)"},
	{"select with default", "var got int\nselect {\ncase ch(\"c1\", nil) <- f(\"v1\", 1):\ncase got = <-ch(\"c2\", nil):\ndefault:\nrec(\"default\")\n}\nshow(@, L, got)"},
	{"select receive into an index", "c := make(chan int, 1)\nc <- 7\na := make([]int, 2)\nselect {\ncase a[f(\"i\", 1)] = <-ch(\"c\", c):\n}\nshow(@, L, a)"},
	{"close and cap", "c := make(chan int, f(\"cap\", 2))\nclose(ch(\"c\", c))\nv, ok := <-ch(\"d\", c)\nshow(@, L, v, ok, cap(ch(\"e\", c)))"},
	// returns
	{"return list", "a, b := func() (int, int) { return f(\"a\", 1), f(\"b\", 2) }()\nshow(@, L, a, b)"},
	{"return through defers", "show(@, L, func() (r int) {\ndefer func() { r += f(\"d1\", 10) }()\ndefer func() { r *= f(\"d2\", 2) }()\nreturn f(\"ret\", 1)\n}())"},
	{"return of a call with calls", "x, y := func() (int, string) { return g2(f(\"a\", 1), f(\"b\", 2)), s(\"c\") }()\nshow(@, L, x, y)"},
	{"defer arguments now, call later", "func() {\ndefer g2(f(\"a\", 1), f(\"b\", 2))\ndefer tp(\"r\", &T{}).add(f(\"c\", 3))\ndefer pickf(\"fn\")(f(\"d\", 4), f(\"e\", 5))\nrec(\"body\")\n}()\nshow(@, L)"},
	{"defer in a loop", "func() {\nfor i := 0; i < 3; i++ {\ndefer f(fmt.Sprint(\"d\", i), i)\n}\nrec(\"end\")\n}()\nshow(@, L)"},
	{"go arguments", "done := make(chan int)\ngo func(a, b int) { done <- a + b }(f(\"a\", 1), f(\"b\", 2))\nrec(\"started\")\nshow(@, L, <-done)"},
	{"panic value and recover", "func() {\ndefer func() { rec(fmt.Sprint(\"recovered \", recover())) }()\ndefer rec(\"deferred\")\npanic(s(\"boom\"))\n}()\nshow(@, L)"},
	// parallel assignment
	{"parallel assignment", "var x, y int\nx, y = f(\"a\", 1), f(\"b\", 2)\nx, y = y+f(\"c\", 10), x+f(\"d\", 20)\nshow(@, L, x, y)"},
	{"index operands before the stores", "a := []int{0, 0, 0}\ni := 0\ni, a[i] = 1, 9\nshow(@, L, i, a)"},
	{"index operands before the stores, reversed", "a := []int{0, 0, 0}\ni := 0\na[i], i = 9, 2\na[i], a[i-1], i = 7, 8, 0\nshow(@, L, i, a)"},
	{"swap elements through calls", "a := []int{1, 2, 3}\na[f(\"i\", 0)], a[f(\"j\", 2)] = a[f(\"k\", 2)], a[f(\"l\", 0)]\nshow(@, L, a)"},
	{"swap through pointers and fields", "t := &T{a: 1}\nx := 5\n*ptr(\"p\", &x), tp(\"t\", t).a = tp(\"u\", t).a, *ptr(\"q\", &x)\nshow(@, L, x, t.a)"},
	{"pointer and its target", "x := 1\ny := 2\np := &x\np, *p = &y, 50\nshow(@, L, x, y, *p)"},
	{"the spec example", "a := []int{0, 0}\nx := []int{5, 6}\nc := make(chan int, 1)\nc <- 3\nvar ok bool\na[f(\"f\", 1)], ok = g3(f(\"h\", 1), f(\"i\", 2)+x[f(\"j\", 1)], <-ch(\"c\", c)), b(\"k\", true)\nshow(@, L, a, ok)"},
	{"multi result into places", "a := make([]int, 2)\nm := map[string]string{}\na[f(\"i\", 1)], m[k(\"key\")] = both(\"p\")\nshow(@, L, a, m)"},
	{"assignment to a map and its length", "m := map[int]int{}\nm[f(\"a\", 1)], m[f(\"b\", 2)] = len(mp2(\"m\", m)), f(\"c\", 9)\nshow(@, L, m)"},
	{"struct fields swapped", "t := T{a: 1, arr: [2]int{2, 3}}\nt.a, t.arr[f(\"i\", 0)], t.arr[f(\"j\", 1)] = t.arr[f(\"k\", 1)], t.a, t.arr[f(\"l\", 0)]\nshow(@, L, t)"},
	{"slice and its element", "a := []int{1, 2, 3}\nb := a\na, a[f(\"i\", 0)] = []int{7, 8, 9}, f(\"v\", 5)\nshow(@, L, a, b)"},
	// operators
	{"binary operands", "show(@, L, f(\"a\", 1)+f(\"b\", 2)*f(\"c\", 3)-f(\"d\", 4)/f(\"e\", 2), (f(\"g\", 1)+f(\"h\", 2))*f(\"i\", 3))"},
	{"short circuit", "show(@, L, b(\"a\", false) && b(\"b\", true), b(\"c\", true) || b(\"d\", false), b(\"e\", true) && b(\"g\", false) || b(\"h\", true), !b(\"i\", false) && (b(\"j\", false) || b(\"l\", true)))"},
	{"comparison operands", "show(@, L, f(\"a\", 1) < f(\"b\", 2), s(\"c\") == s(\"c\"), mk(\"d\") == mk(\"e\"), f(\"g\", 1) == f(\"h\", 1) && f(\"i\", 2) != f(\"j\", 2))"},
	{"string concatenation", "show(@, L, s(\"a\")+s(\"b\")+s(\"c\"), s(\"d\")+fmt.Sprint(f(\"e\", 1))+s(\"g\"))"},
	{"division by a zero call", "show(@, L, f(\"a\", 1)/f(\"z\", 0)+f(\"never\", 1))"},
	{"shift operands", "show(@, L, f(\"a\", 1)<<f(\"n\", 3), f(\"b\", 64)>>f(\"m\", 2)<<f(\"o\", 1))"},
	{"unary and address", "x := 5\nshow(@, L, -f(\"a\", 1) + ^f(\"b\", 2), *ptr(\"p\", &x)+*ptr(\"q\", &x), &tp(\"t\", &T{a: 3}).a != nil)"},
	// statements
	{"for clauses", "n := 0\nfor i := f(\"init\", 0); i < f(\"cond\", 2); i += f(\"post\", 1) {\nn += f(\"body\", 1)\n}\nshow(@, L, n)"},
	{"range expression once", "n := 0\nfor i, v := range sl(\"s\", []int{4, 5}) {\nn += f(\"body\", i*v)\n}\nfor range f(\"count\", 2) {\nn += f(\"tick\", 1)\n}\nfor k := range mp(\"m\", map[string]int{\"a\": 1}) {\nn += len(k)\n}\nshow(@, L, n)"},
	{"range over an array copy", "a := [3]int{1, 2, 3}\nn := 0\nfor i, v := range a {\na[2] = 10\nn += f(\"body\", v) + i\n}\nb := [3]int{1, 2, 3}\nfor i, v := range &b {\nb[2] = 10\nn += f(\"ptr\", v) + i\n}\nshow(@, L, n, a, b)"},
	{"range into places", "a := make([]int, 3)\nvar t T\nfor a[f(\"i\", 0)], t.a = range sl(\"s\", []int{7, 8}) {\nrec(\"body\")\n}\nshow(@, L, a, t.a)"},
	{"range over a string and a channel", "n := 0\nfor i, r := range s(\"h\\u00e9\") {\nn += f(\"r\", i) + int(r)\n}\nc := make(chan int, 2)\nc <- 1\nc <- 2\nclose(c)\nfor v := range ch(\"c\", c) {\nn += f(\"v\", v)\n}\nshow(@, L, n)"},
	{"range over a function", "n := 0\nfor v := range seq(\"seq\", 3) {\nif v == 2 {\nbreak\n}\nn += f(\"body\", v)\n}\nshow(@, L, n)"},
	{"switch tag and cases", "r := \"\"\nswitch f(\"tag\", 2) {\ncase f(\"c1\", 1), f(\"c2\", 2), f(\"c3\", 3):\nr = \"first\"\ncase f(\"c4\", 2):\nr = \"second\"\ndefault:\nr = \"default\"\n}\nshow(@, L, r)"},
	{"switch without tag and fallthrough", "r := \"\"\nswitch x := f(\"init\", 1); {\ncase b(\"c1\", false):\nr = \"1\"\ncase b(\"c2\", true):\nr = fmt.Sprint(\"2 \", x)\nfallthrough\ncase b(\"c3\", false):\nr += \" 3\"\ndefault:\nr += \" d\"\n}\nshow(@, L, r)"},
	{"type switch operand", "r := \"\"\nswitch v := an(\"x\", f(\"v\", 3)).(type) {\ncase string:\nr = v\ncase int:\nr = fmt.Sprint(v + f(\"body\", 1))\n}\nshow(@, L, r)"},
	{"if with initializer", "r := 0\nif x, y := f(\"a\", 1), f(\"b\", 2); f(\"cond\", x) < y {\nr = f(\"then\", 1)\n} else if z := f(\"c\", 3); z > f(\"d\", 9) {\nr = 2\n} else {\nr = f(\"else\", 3)\n}\nshow(@, L, r)"},
	{"var declarations", "var x, y = f(\"a\", 1), f(\"b\", 2)\nvar (\nz = f(\"c\", x)\nw = f(\"d\", y) + z\n)\nu, v := pair(\"p\")\nshow(@, L, x, y, z, w, u, v)"},
	{"increment of a call place", "a := []int{1, 2}\nt := &T{}\na[f(\"i\", 1)]++\ntp(\"t\", t).a--\nsl(\"s\", a)[f(\"j\", 0)]--\n*ptr(\"p\", &a[0]) += f(\"v\", 5)\nshow(@, L, a, t.a)"},
	{"labelled loops", "n := 0\nouter:\nfor i := f(\"i0\", 0); i < 3; i++ {\nfor j := f(\"j0\", 0); j < 3; j++ {\nif f(\"test\", i*j) == 2 {\ncontinue outer\n}\nif i == 2 {\nbreak outer\n}\nn++\n}\n}\nshow(@, L, n)"},
	{"nil pointer store after the value", "var t *T\nt.a = f(\"v\", 1)\nshow(@, L, t)"},
	{"nil pointer in an argument list", "var t *T\nshow(@, L, g2(f(\"a\", 1), t.a), f(\"never\", 2))"},
	{"closure captures in order", "x := 0\ninc := func(n string) int { x++; rec(n); return x }\nshow(@, L, g3(inc(\"a\"), inc(\"b\"), inc(\"c\")), []int{inc(\"d\"), inc(\"e\")}, x)"},
	{"array value copied before the call", "a := [2]int{1, 2}\nshow(@, L, takeArr(\"t\", a, f(\"v\", 9)), a)"},
	{"append operands", "a := make([]int, 0, 4)\na = append(a, f(\"a\", 1))\nb := append(sl(\"s\", a), f(\"b\", 2))\nc := append(sl(\"t\", a), f(\"c\", 3))\nshow(@, L, a, b, c, len(a), b[1])"},
	{"copy of the slice header before the call", "a := []int{1, 2, 3}\nshow(@, L, g2(a[0], grow(\"g\", &a)), len(a), a[0])"},
}

func main() {
	skip := map[int]bool{}
	if len(os.Args) > 1 {
		if f, err := os.Open(os.Args[1]); err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				var n int
				if _, err := fmt.Sscan(sc.Text(), &n); err == nil {
					skip[n] = true
				}
			}
		}
	}
	var out strings.Builder
	out.WriteString(`package main

import (
	"fmt"
	"iter"
	"strings"
)

type T struct {
	a   int
	b   string
	arr [2]int
}
type Outer struct {
	T
	n int
}
type PairOf[A, B any] struct {
	first  A
	second B
}
type adder interface{ add(int) int }

var trace []string

func rec(name string)           { trace = append(trace, name) }
func f(name string, v int) int  { rec(name); return v }
func b(name string, v bool) bool { rec(name); return v }
func s(name string) string      { rec(name); return name }
func k(name string) string      { rec("key:" + name); return name }
func sl(name string, x []int) []int { rec(name); return x }
func mp(name string, m map[string]int) map[string]int { rec(name); return m }
func mp2(name string, m map[int]int) map[int]int { rec(name); return m }
func ch(name string, c chan int) chan int { rec(name); return c }
func ptr(name string, p *int) *int { rec(name); return p }
func tp(name string, t *T) *T    { rec(name); return t }
func mk(name string) T          { rec(name); return T{a: 1} }
func an(name string, x any) any { rec(name); return x }
func ad(name string, x adder) adder { rec(name); return x }
func g2(x, y int) int           { rec("g2"); return x*10 + y }
func g3(x, y, z int) int        { rec("g3"); return x*100 + y*10 + z }
func sum(xs ...int) (n int) {
	rec("sum")
	for _, x := range xs {
		n += x
	}
	return
}
func pair(name string) (int, int)    { rec(name); return 3, 4 }
func both(name string) (int, string) { rec(name); return 3, "four" }
func pickf(name string) func(int, int) int { rec(name); return g2 }
func pickT[X any](x, y X) X      { rec("pickT"); return y }
func takeArr(name string, a [2]int, v int) [2]int { rec(name); a[0] = v; return a }
func grow(name string, p *[]int) int { rec(name); *p = append([]int{99}, *p...); return len(*p) }
func seq(name string, n int) iter.Seq[int] {
	rec(name)
	return func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			rec(fmt.Sprint("yield", i))
			if !yield(i) {
				rec("stopped")
				return
			}
		}
	}
}
func (t *T) add(n int) int   { rec("add"); t.a += n; return t.a }
func (t T) get(n int) int    { rec("get"); return t.a + n }
func (t *T) chain(n int) *T  { rec(fmt.Sprint("chain", n)); t.a += n; return t }

func show(id int, label string, xs ...any) {
	fmt.Printf("%05d %s | %s |", id, label, strings.Join(trace, " "))
	for _, x := range xs {
		fmt.Printf(" %v", x)
	}
	fmt.Println()
}
func guard(id int, label string) {
	if r := recover(); r != nil {
		fmt.Printf("%05d %s | %s | PANIC %v\n", id, label, strings.Join(trace, " "), r)
	}
}
`)
	var calls []string
	for i, un := range units {
		id := i + 1
		if skip[id] {
			continue
		}
		label := fmt.Sprintf("%q", un.label)
		body := strings.ReplaceAll(un.body, "show(@, L)", "show(@, L, \"\")")
		body = strings.ReplaceAll(strings.ReplaceAll(body, "@", fmt.Sprint(id)), ", L,", ", "+label+",")
		fmt.Fprintf(&out, "\nfunc u%d() {\n\ttrace = nil\n\tdefer guard(%d, %s)\n%s\n}\n", id, id, label, body)
		calls = append(calls, fmt.Sprintf("u%d", id))
	}
	out.WriteString("\nfunc main() {\n")
	for _, c := range calls {
		out.WriteString("\t" + c + "()\n")
	}
	out.WriteString("}\n")
	fmt.Print(out.String())
	fmt.Fprintln(os.Stderr, "units:", len(units), "skipped:", len(skip))
}
