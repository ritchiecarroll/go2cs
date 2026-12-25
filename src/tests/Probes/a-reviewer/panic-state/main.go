// gen17: the state a panic leaves when it interrupts a statement. Every unit runs one statement that panics part
// way through, recovers, and prints what the statement had already changed: the place X (six kinds of place), a
// counter of the calls that ran, and the arrays, slices, maps and structs beside it.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const pre = `package main

import "fmt"

type P struct{ a, b int }

func (p P) get() int   { return p.a }
func (p *P) getp() int { return p.b }

type T struct{ f int }

type shape interface{ area() int }

var G int

func idx(n int) int { return n }

func two(a, b int) int { return a + b }

func pair(n int) (int, int) { return n, n + 1 }

func show(id int, label string, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Printf("%05d %s | ESCAPED %v\n", id, label, e)
		}
	}()
	fmt.Printf("%05d %s | %s\n", id, label, f())
}
`

type storage struct{ name, decl, x string }

var storages = []storage{
	{"local", "x := 1", "x"},
	{"global", "G = 1", "G"},
	{"deref", "p := new(int)\n*p = 1", "(*p)"},
	{"slice element", "xs := []int{1}", "xs[0]"},
	{"map element", `xm := map[string]int{"k": 1}`, `xm["k"]`},
	{"field by pointer", "t := &T{f: 1}", "t.f"},
}

var stmts = []string{
	"X = pan()",
	"X = side() + pan()",
	"X = pan() + side()",
	"X += pan()",
	"X -= side() + pan()",
	"X, y = 5, pan()",
	"y, X = pan(), 5",
	"X, y = bump(), pan()",
	"X, y = 5, a[idx(9)]",
	"X = a[idx(9)]",
	"a[idx(9)] = bump()",
	"a[bump()] = pan()",
	"a[idx(9)], X = 1, 5",
	"X, a[idx(9)] = 5, 1",
	"X, a[idx(9)] = bump(), side()",
	"a[0], a[1], a[idx(9)] = 7, 8, 9",
	"a[idx(9)], a[0], a[1] = 7, 8, 9",
	"np.a = bump()",
	"np.a, X = 1, 5",
	"X, np.a = 5, 1",
	"X, y, np.a = 5, 6, 1",
	`nm["k"] = bump()`,
	`X, nm["k"] = 5, 1`,
	`nm["k"], X = 1, 5`,
	"*pi = bump()",
	"X, *pi = 5, 1",
	"*pi, X = 1, 5",
	"X = *pi",
	"X, y = 5, *pi",
	"sl = append(sl, bump(), pan())",
	"sl[idx(5)], X = 1, 5",
	"X, sl[idx(5)] = 5, 1",
	"sl[0], sl[1], sl[idx(7)] = 7, 8, 9",
	"sl = sl[:idx(9)]",
	"X = len(sl[idx(1):idx(9)])",
	"X = sl[bump()+5]",
	"a[1], X = sl[idx(9)], 5",
	"s2 := sl[:1]\ns2[idx(2)] = bump()",
	"copy(sl, a[idx(2):idx(1)])",
	`mm["b"] = pan()`,
	`mm["b"], X = pan(), 5`,
	`mm["b"], X = 5, pan()`,
	`mm["a"] += pan()`,
	`mm["z"] += pan()`,
	`mm["z"], mm["y"] = side(), pan()`,
	`mm = map[string]int{"x": bump(), "y": pan()}`,
	"*pp = P{bump(), pan()}",
	"pp.a, pp.b = bump(), pan()",
	"pp.a, pp.b = 5, a[idx(9)]",
	"pp.a, np.b = 5, 6",
	"*pp = *np",
	"*np = *pp",
	"a = [3]int{bump(), pan(), side()}",
	"a[0], a[1] = 5, pan()",
	"a = *pa",
	"X = len(pa)",
	"for i := range pa {\nX += i\n}",
	"for i, v := range pa {\nX += i + v\n}",
	"X = pa[idx(1)]",
	"X = two(bump(), pan())",
	"X = two(pan(), bump())",
	"X, y = pair(pan())",
	"X, y = bp()",
	"X, y = pair(a[idx(9)])",
	"X++\na[idx(9)]++\ny++",
	"np.a++",
	"X = e.(int)",
	"X, y = 5, e.(int)",
	"X, y = e.(int), 5",
	"X = y / idx(0)",
	"X, y = 5, y/idx(0)",
	"X /= idx(0)",
	"X %= idx(0)",
	"defer func(int, int) { cnt += 1000 }(bump(), pan())",
	"defer func() { cnt += 1000 }()\nX = pan()",
	"go func(int, int) {}(bump(), pan())",
	"for i := range 5 {\nX += i\nif i == 3 {\npan()\n}\ny = i\n}",
	"for X = 0; X < 10; X++ {\ny += a[X]\n}",
	"X = func() int {\ndefer func() { y = 99 }()\nreturn pan()\n}()",
	"if bump() == 1 && pan() == 1 {\nX = 5\n}",
	"if bump() == 2 && pan() == 1 {\nX = 5\n}\ny = 77\npan()",
	"switch pan() {\ncase 1:\nX = 5\n}",
	"switch bump() {\ncase pan():\nX = 5\ncase 1:\nX = 6\n}",
	"X, y = y, X\npan()",
	"X = int(str[idx(9)])",
	"X = len(str[idx(2):idx(1)])",
	"X = [2]int(sl[:1])[0]",
	"X = np.get()",
	"X = np.getp()",
	"f := np.get\nX = 5\nX = f()",
	"f := np.getp\nX = 5\nX = f()",
	"X = sh.area()",
	"X, y = 5, sh.area()",
	"X = bump() + fn()",
	"X = fn() + bump()",
	"close(nc)",
	"cc := make(chan int, 1)\nclose(cc)\ncc <- bump()",
	"cc := make(chan int, 1)\nclose(cc)\nX = 5\nclose(cc)",
	"X = <-func() chan int { panic(\"p\") }()",
	"X = func() (r int) {\ndefer func() { r += 1000 }()\nr = 5\npan()\nreturn 6\n}()",
	"func() {\ndefer func() { X += 1000 }()\nX = 5\nX = pan()\n}()",
	"X = func() (r int) {\ndefer func() {\nrecover()\nr += 1000\n}()\nr = 5\nreturn two(bump(), pan())\n}()",
	"X, y = func() (r, q int) {\ndefer func() { recover() }()\nr, q = 5, 6\nreturn side(), pan()\n}()",
	"X, y = func() (r, q int) {\ndefer func() { recover() }()\nr, q = 5, 6\nr, q = 7, pan()\nreturn\n}()",
	"X, y = func() (r, q int) {\ndefer func() { recover() }()\nr = 5\nq = a[idx(9)]\nreturn 8, 9\n}()",
	"X = func() int {\nr := 5\ndefer func() {\nrecover()\nr = 9\n}()\nreturn r + pan()\n}()",
	"X = func() (r int) {\ndefer func() { recover() }()\nreturn 5 + a[idx(9)]\n}() + 1",
	"X = func() (r int) {\ndefer func() { recover() }()\nfor r = 0; r < 10; r++ {\ny += a[r]\n}\nreturn -1\n}()",
	"arr2 := func() (r [3]int) {\ndefer func() { recover() }()\nr[0] = 5\nr[1] = pan()\nreturn\n}()\nX = arr2[0] + arr2[1]",
	"st := func() (r P) {\ndefer func() { recover() }()\nr.a = 5\nr = P{bump(), pan()}\nreturn\n}()\nX += st.a + st.b",
	"sl2 := func() (r []int) {\ndefer func() { recover() }()\nr = append(r, 1)\nr = append(r, bump(), pan())\nreturn nil\n}()\nX += len(sl2)",
	"er := func() (err error) {\ndefer func() {\nif r := recover(); r != nil {\nerr = fmt.Errorf(\"got %v\", r)\n}\n}()\nX = 5\nX = pan()\nreturn nil\n}()\ny = len(er.Error())",
}

func main() {
	skip := map[int]bool{}
	for _, a := range os.Args[1:] {
		f, err := os.Open(a)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if n, err := strconv.Atoi(strings.TrimSpace(sc.Text())); err == nil {
				skip[n] = true
			}
		}
		f.Close()
	}
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	w.WriteString(pre)
	id := 0
	var ids []int
	var labels []string
	for si, st := range stmts {
		for _, sto := range storages {
			id++
			if skip[id] {
				continue
			}
			body := strings.ReplaceAll(st, "X", sto.x)
			fmt.Fprintf(w, "\nfunc u%05d() (out string) {\n%s\n", id, sto.decl)
			fmt.Fprintf(w, "y, cnt := 2, 0\na := [3]int{10, 20, 30}\nsl := []int{1, 2, 3}\nmm := map[string]int{\"a\": 1}\npp := &P{1, 2}\nstr := \"abc\"\n")
			fmt.Fprintf(w, "var np *P\nvar nm map[string]int\nvar pi *int\nvar pa *[3]int\nvar e any = \"s\"\nvar sh shape\nvar fn func() int\nvar nc chan int\n")
			fmt.Fprintf(w, "side := func() int {\ncnt++\nreturn 7\n}\nbump := func() int {\n%s += 100\nreturn 1\n}\npan := func() int {\ncnt += 10\npanic(\"p\")\n}\nbp := func() (int, int) {\n%s += 100\npanic(\"p\")\n}\n", sto.x, sto.x)
			fmt.Fprintf(w, "_, _, _, _, _, _, _, _, _, _, _, _ = side, bump, pan, bp, np, nm, pi, pa, e, sh, fn, nc\n_ = str\n")
			fmt.Fprintf(w, "defer func() {\nr := recover()\nout = fmt.Sprint(r, \"|\", %s, y, cnt, a, sl, mm, *pp, len(nm))\n}()\n", sto.x)
			fmt.Fprintf(w, "%s\nreturn\n}\n", body)
			ids = append(ids, id)
			labels = append(labels, fmt.Sprintf("stmt %d; %s", si, sto.name))
		}
	}
	fmt.Fprintf(w, "\nfunc main() {\n")
	for i, n := range ids {
		fmt.Fprintf(w, "show(%d, %q, u%05d)\n", n, labels[i], n)
	}
	fmt.Fprintf(w, "}\n")
}
