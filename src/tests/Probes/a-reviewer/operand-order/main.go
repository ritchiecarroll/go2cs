// gen15: operand reads against calls that change what the operand reads. Every unit has a place X holding a value and a
// call B that changes X and returns another value; the forms put X and B in every operand position, so the output tells
// whether X was read before or after B ran. Reference: gc's order (cmd/compile walk/order.go).
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type typ struct {
	name, T, v1, v2, mutIn, ret string
	exprs, stmts              []string
}

type storage struct {
	name, setup, read, lv string
	whole, addr, param   bool
	topfn                bool
}

var storages = []storage{
	{name: "local", setup: "var x $T = $V1", read: "x", lv: "x", addr: true},
	{name: "global", setup: "g_$N = $V1", read: "g_$N", lv: "g_$N", addr: true},
	{name: "global, top-level call", setup: "g_$N = $V1", read: "g_$N", lv: "g_$N", addr: true, topfn: true},
	{name: "deref", setup: "p := new($T)\n*p = $V1", read: "*p", lv: "(*p)", addr: true},
	{name: "slice element", setup: "s := []$T{$V1, $V1}", read: "s[0]", lv: "s[0]", addr: true},
	{name: "array element", setup: "a := [2]$T{$V1, $V1}", read: "a[0]", lv: "a[0]", addr: true},
	{name: "map element", setup: "m := map[string]$T{\"k\": $V1}", read: "m[\"k\"]", lv: "m[\"k\"]", whole: true},
	{name: "field by pointer", setup: "t := &struct {\npad int\nf $T\n}{f: $V1}", read: "t.f", lv: "t.f", addr: true},
	{name: "field by value", setup: "var t struct {\npad int\nf $T\n}\nt.f = $V1", read: "t.f", lv: "t.f", addr: true},
	{name: "parameter", read: "x", lv: "x", addr: true, param: true},
}

// In a form: X reads the place, B calls the changer, AX is &X (left out for a map element).
var types = []typ{
	{name: "int", T: "int", v1: "1", v2: "11", mutIn: "$L += 10", ret: "100",
		exprs: []string{
			"X + B", "B + X", "X + B + X", "X*2 + B", "-X + B", "X - B", "X == B", "X < B", "B > X", "X != 0 && B > 0 && X > 5", "X == 1 || B > 0",
			"B > 0 && X > 5", "two(X, B)", "two(B, X)", "three(X, B, X)", "[]int{X, B, X}", "[3]int{X, B, X}", "P{X, B}", "P{b: B, a: X}", "*&P{X, B}",
			"map[int]int{X: B}", "map[int]int{B: X}", "anyTwo(X, B)", "anyTwo(any(X), B)", "fmt.Sprint(X, B, X)", "min(X, B, X)", "max(X, B)",
			"int64(X) + int64(B)", "float64(X) / float64(B)", "X<<1 | B", "big[X] + B", "len(big[X:B])", "len(big[B-99 : X+120])", "cap(big[X : X+B : X+B+X])",
			"bigs[X:B]", "len(bigarr[X:B])", "len((*bigp)[X:B])", "len(big[X:]) + B", "string(rune('a'+X)) + fmt.Sprint(B)", "*new(X) + B",
			"func() int { return X }() + B", "X + func() int { return B }()", "append([]int{}, X, B, X)", "append(big[:0:0], X, B)", "cap(make([]int, X, B))",
			"complex(float64(X), float64(B))", "ident(X) + B", "X + ident(B) + X", "*ptr(X) + B", "[2]int{X, B}[0]", "P{X, B}.sum()", "(&P{X, B}).psum()",
			"X + B*X", "(X + B) * (X + B)", "X + max(B, X)", "pair(X, B)", "tri(X, B, X)", "outs(X, B, X)", "[]any{X, B, X}", "map[string]any{\"x\": X, \"b\": B}",
			"struct {\nv any\nw int\n}{X, B}", "any(X) == any(B)", "X == B == (X == 1)", "bigarr[X] + bigarr[B]", "big[X:B][0]", "bigs[X] + bigs[B]",
		},
		stmts: []string{
			"v, w := X, B\no = append(o, v, w)", "var v, w = B, X\no = append(o, v, w)", "v, w := 0, 0\nv, w = X, B\no = append(o, v, w)", "v := X\nv += B\no = append(o, v)",
			"var arr [20]int\narr[X] = B\no = append(o, arr[1], arr[11])", "sl := make([]int, 20)\nsl[X] = B\no = append(o, sl[1], sl[11])",
			"mm := map[int]int{}\nmm[X] = B\no = append(o, mm)", "sl := make([]int, 20)\nsl[X], sl[X+1] = B, X\no = append(o, sl[1], sl[2], sl[11], sl[12])",
			"sl := make([]int, 20)\nsl[X] += B\no = append(o, sl[1], sl[11])", "mm := map[int]int{}\nmm[X] += B\no = append(o, mm)",
			"v, w := func() (int, int) { return X, B }()\no = append(o, v, w)", "func() { defer func(a, b int) { o = append(o, a, b) }(X, B) }()",
			"ch := make(chan int, 1)\nch <- X + B\no = append(o, <-ch)", "switch X {\ncase B:\no = append(o, \"case\")\ncase 1:\no = append(o, \"one\")\ndefault:\no = append(o, \"default\")\n}",
			"switch v := X; {\ncase v < B:\no = append(o, \"lt\", v)\n}", "if v := X; B > v {\no = append(o, v)\n}", "for i := X; i < B; i += 60 {\no = append(o, i)\n}",
			"var iface any = X\no = append(o, iface, B)", "vals := []any{X, B, X}\no = append(o, vals...)", "fn := two\no = append(o, fn(X, B))",
			"sl := make([]int, 20)\nsl[B-99] = X\no = append(o, sl[1])", "pv := new(int)\nsl := make([]int, 2)\n*pv, sl[0] = X, B\no = append(o, *pv, sl[0])",
			"X = B + X", "X += B", "var w int\nX, w = B, X\no = append(o, w)", "var w int\nw, X = X, B\no = append(o, w)", "X, X = B, X+1000",
			"v, w := retTwo(X, B)\no = append(o, v, w)", "sl := make([]int, 20)\nsl[X]++\nsl[B-100+X]--\no = append(o, sl[1], sl[11], sl[21%20])",
			"var st struct{ a, b, c int }\nst.a, st.b, st.c = X, B, X\no = append(o, st)", "for i, v := range []int{X, B, X} {\no = append(o, i, v)\n}",
			"go func(a, b int, done chan string) { done <- two(a, b) }(X, B, done)\no = append(o, <-done)", "v := X\nw := B\no = append(o, v, w)",
			"AX2 := X\n_ = AX2\npv := AX\nw := *pv + B + *pv\no = append(o, w)", "select {\ncase done <- two(X, B):\no = append(o, <-done)\ndefault:\n}",
		}},
	{name: "struct", T: "P", v1: "P{1, 2}", v2: "P{11, 2}", mutIn: "$L.a += 10", ret: "P{100, 100}",
		exprs: []string{
			"X == B", "B == X", "X != B", "pair(X, B)", "pair(B, X)", "[]P{X, B, X}", "[2]P{X, B}", "any(X) == any(B)", "outs(X, B, X)", "X.a + B.a", "X.a + B.a + X.a",
			"len(map[P]int{X: 1, B: 2})", "*new(X) == B", "struct{ p, q P }{X, B}", "X.sum() + B.sum()", "X.sum() + B.a", "anyTwo(X, B)", "ident(X).a + B.a",
			"X == P{B.a - 99, 2}", "X == ident(B)", "tri(X, B, X)", "[]any{X, B, X}", "map[P]string{X: \"x\", B: \"b\"}[P{1, 2}]", "P{X.a, B.a}", "X.a == 1 && B.a == 100 && X.a == 11",
			"AX.psum() + B.a", "AX.a + B.a", "*AX == B",
		},
		stmts: []string{
			"v, w := X, B\no = append(o, v, w)", "var iface any = X\no = append(o, iface, B)", "v, w := retTwo(X, B)\no = append(o, v, w)", "X = B", "var w P\nX, w = B, X\no = append(o, w)",
			"var w P\nw, X = X, B\no = append(o, w)", "sl := make([]P, 2)\nsl[0], sl[1] = X, B\no = append(o, sl)", "mm := map[P]int{}\nmm[X] = B.a\no = append(o, mm)",
			"switch X {\ncase B:\no = append(o, \"case\")\ncase P{1, 2}:\no = append(o, \"one\")\ndefault:\no = append(o, \"default\")\n}", "func() { defer func(a, b P) { o = append(o, a, b) }(X, B) }()",
			"mv := X.sum\no = append(o, mv()+B.a, mv())", "v := X\nw := B\nv.a++\no = append(o, v, w)",
		}},
	{name: "array", T: "Arr", v1: "Arr{1, 2}", v2: "Arr{11, 2}", mutIn: "$L[0] += 10", ret: "Arr{100, 100}",
		exprs: []string{
			"X == B", "B == X", "pair(X, B)", "pair(B, X)", "[]Arr{X, B, X}", "X[0] + B[0]", "X[0] + B[0] + X[0]", "X[B[0]-100]", "outs(X, B, X)", "any(X) == any(B)",
			"len(X) + B[0]", "anyTwo(X, B)", "*new(X) == B", "X == Arr{B[0] - 99, 2}", "tri(X, B, X)", "[]any{X, B, X}", "len(map[Arr]int{X: 1, B: 2})", "struct{ p, q Arr }{X, B}",
			"len(AX[:]) + B[0] + AX[0]", "AX[0] + B[0]", "*AX == B", "X[0] == 1 && B[0] == 100 && X[0] == 11",
		},
		stmts: []string{
			"v, w := X, B\no = append(o, v, w)", "var iface any = X\no = append(o, iface, B)", "v, w := retTwo(X, B)\no = append(o, v, w)", "X = B", "var w Arr\nX, w = B, X\no = append(o, w)",
			"for i, v := range X {\nif i == 0 {\nB\n}\no = append(o, i, v)\n}", "switch X {\ncase B:\no = append(o, \"case\")\ncase Arr{1, 2}:\no = append(o, \"one\")\ndefault:\no = append(o, \"default\")\n}",
			"v := X\nw := B\nv[1]++\no = append(o, v, w)", "sl := AX[:]\n_ = sl",
		}},
	{name: "string", T: "string", v1: "\"a\"", v2: "\"b!\"", mutIn: "$L += \"!\"", ret: "\"Z\"",
		exprs: []string{
			"X + B", "B + X", "X + B + X", "X == B", "X < B", "len(X) + len(B)", "X[0] + B[0]", "X[:1] + B", "[]string{X, B, X}", "outs(X, B, X)", "pair(X, B)", "pair(B, X)",
			"string(append([]byte(X), B...))", "strings.Repeat(X, len(B)+1)", "len(map[string]int{X: 1, B: 2})", "anyTwo(X, B)", "X + B + X + B", "X + ident(B)", "[]byte(X)[0] + B[0]",
			"[]rune(X)[0] + rune(B[0])", "strings.ToUpper(X) + B", "X == \"a\" && B == \"Z\" && X == \"a!\"", "any(X) == any(B)", "fmt.Sprintf(\"%s-%s-%s\", X, B, X)", "X + string(B[0]) + X",
		},
		stmts: []string{
			"v, w := X, B\no = append(o, v, w)", "X = B + X", "X += B", "var w string\nX, w = B, X\no = append(o, w)", "for i, r := range X {\nif i == 0 {\nB\n}\no = append(o, i, r)\n}",
			"switch X {\ncase B:\no = append(o, \"case\")\ncase \"a\":\no = append(o, \"one\")\ndefault:\no = append(o, \"default\")\n}", "mm := map[string]string{}\nmm[X] = B\no = append(o, mm)",
		}},
	{name: "slice", T: "[]int", v1: "[]int{1, 2, 3}", v2: "[]int{11, 12, 13}", mutIn: "$L = $L[1:]", ret: "[]int{100}",
		exprs: []string{
			"len(X) + len(B)", "X[0] + B[0]", "X[0] + B[0] + X[0]", "append(X[:1:1], B...)", "[][]int{X, B, X}", "outs(X, B, X)", "pair([2]int(X), [2]int{B[0]})", "*(*[2]int)(X) == [2]int{B[0], 3}",
			"X[B[0]-100]", "X[1:len(B)+1]", "X == nil || len(B) > 0", "slices.Equal(X, B)", "pair(X, B)", "pair(B, X)", "anyTwo(X, B)", "len(X[len(B):])", "cap(X) + cap(B)", "X[len(X)-1] + B[0]",
			"tri(X, B, X)", "append(append([]int{}, X...), B...)", "X[0:len(B):len(B)+1]", "[2]int(X)[0] + B[0]", "(*[2]int)(X)[0] + B[0]", "len(X) == 3 && len(B) == 1 && len(X) == 2",
		},
		stmts: []string{
			"v, w := X, B\no = append(o, v, w)", "dst := make([]int, 3)\nn := copy(dst, X) + B[0]\no = append(o, n, dst)", "X = append(X, B...)", "var w []int\nX, w = B, X\no = append(o, w)",
			"for i, v := range X {\nif i == 0 {\nB\n}\no = append(o, i, v)\n}", "X[0] = B[0]", "X[0], X[1] = B[0], X[0]", "X[len(B)] = len(X)", "arr := [2]int(X)\nw := B\no = append(o, arr, w)",
			"X[0] += B[0]",
		}},
	{name: "pointer", T: "*int", v1: "&i1", v2: "&i2", mutIn: "$L = &i2", ret: "&i100",
		exprs: []string{
			"*X + *B", "X == B", "two(*X, *B)", "derefs(X, B, X)", "len(map[*int]int{X: 1, B: 2})", "map[*int]string{X: \"x\", B: \"b\"}[&i1]", "map[*int]string{B: \"b\", X: \"x\"}[&i2]",
			"X == &i1 && B == &i100 && X == &i2", "*X + *B + *X", "*ident(X) + *B", "any(X) == any(B)", "[]bool{X == &i1, B == &i100, X == &i2}", "*[]*int{X, B, X}[2]", "*struct{ p, q *int }{X, B}.p",
		},
		stmts: []string{
			"v, w := X, B\no = append(o, *v, *w)", "var w *int\nX, w = B, X\no = append(o, *w)", "mm := map[*int]int{}\nmm[X] = *B\no = append(o, mm[&i1], mm[&i2])", "v := *X\n*X = *B + 0\no = append(o, v, i1, i2)\ni1, i2 = 1, 11",
			"switch X {\ncase B:\no = append(o, \"case\")\ncase &i1:\no = append(o, \"one\")\ndefault:\no = append(o, \"default\")\n}",
		}},
	{name: "interface", T: "any", v1: "1", v2: "11", mutIn: "$L = 11", ret: "any(100)",
		exprs: []string{
			"X == B", "X.(int) + B.(int)", "outs(X, B, X)", "[]any{X, B, X}", "anyTwo(X, B)", "X.(int) + B.(int) + X.(int)", "pair(X, B)", "X == 1 && B == 100 && X == 11", "len(map[any]int{X: 1, B: 2})",
			"fmt.Sprint(X, B, X)", "X != nil && B != nil && X == 11", "ident(X) == B",
		},
		stmts: []string{
			"v, w := X, B\no = append(o, v, w)", "switch v := X.(type) {\ncase int:\no = append(o, v, B, v)\n}", "v, ok := X.(int)\nw := B\no = append(o, v, ok, w)", "var w any\nX, w = B, X\no = append(o, w)",
			"switch X {\ncase B:\no = append(o, \"case\")\ncase 1:\no = append(o, \"one\")\ndefault:\no = append(o, \"default\")\n}",
		}},
	{name: "func value", T: "Fn", v1: "f1", v2: "f11", mutIn: "$L = f11", ret: "Fn(f100)",
		exprs: []string{
			"X() + B()", "B() + X()", "X() + B() + X()", "calls(X, B, X)", "two(X(), B())", "X() == 1 && B() == 100 && X() == 11", "ident(X)() + B()", "[]Fn{X, B, X}[2]()",
		},
		stmts: []string{
			"v, w := X, B\no = append(o, v(), w())", "func() { defer func(a, b Fn) { o = append(o, a(), b()) }(X, B) }()", "func() {\ndefer X()\nB\n}()", "var w Fn\nX, w = B, X\no = append(o, w())",
		}},
	{name: "map", T: "map[string]int", v1: "map[string]int{\"k\": 1}", v2: "map[string]int{\"k\": 11}", mutIn: "$L = map[string]int{\"k\": 11}", ret: "map[string]int{\"k\": 100}",
		exprs: []string{
			"X[\"k\"] + B[\"k\"]", "B[\"k\"] + X[\"k\"]", "X[\"k\"] + B[\"k\"] + X[\"k\"]", "len(X) + len(B)", "outs(X, B, X)", "pair(X, B)", "two(X[\"k\"], B[\"k\"])", "[]map[string]int{X, B, X}",
		},
		stmts: []string{
			"v, ok := X[\"k\"]\nw := B\no = append(o, v, ok, w)", "X[\"k\"] = B[\"k\"]", "X[\"k\"] += B[\"k\"]", "X[\"n\"], X[\"k\"] = B[\"k\"], X[\"k\"]+5", "delete(X, string(rune(B[\"k\"]+7)))",
			"for k, v := range X {\nB\no = append(o, k, v)\n}",
		}},
	{name: "int more", T: "int", v1: "1", v2: "11", mutIn: "$L += 10", ret: "100",
		exprs: []string{
			"two(pass2(X, B))", "fmt.Sprint(pass2(X, B))", "two(pass2(B, X))", "outs(pass2any(X, B))", "mm4[X+B]", "mm4[B] + X", "mm4[X] + mm4[B]", "G{X}.get() + B", "(&G{X}).pget() + B",
			"gOf(X).get() + B", "len(mk(X, B)) + mk(X, B)[0]", "three(X, mm4[B], X)", "two(mm4[X], B)",
		},
		stmts: []string{
			"v, w := pass2(X, B)\no = append(o, v, w)", "var v, w = pass2(X, B)\no = append(o, v, w)", "var v, w int\nv, w = pass2(X, B)\no = append(o, v, w)",
			"if v, w := pass2(X, B); v < w {\no = append(o, v, w)\n}", "switch v, w := pass2(X, B); {\ncase v < w:\no = append(o, v, w)\n}",
			"for v, w := pass2(X, B); v < w; v += 200 {\no = append(o, v, w)\n}", "v, ok := mm4[X+B]\no = append(o, v, ok)", "v, ok := mm4[B+X]\no = append(o, v, ok)",
			"if v, ok := mm4[X+B]; ok {\no = append(o, v)\n}", "v, ok := anyOf(X, B).(int)\no = append(o, v, ok)", "v, ok := <-chOf(X, B)\no = append(o, v, ok)",
			"var w int\nX, w = pass2(B, X)\no = append(o, w)", "var arr [200]int\narr[X], arr[X+1] = pass2(B, X)\no = append(o, arr[1], arr[2], arr[11], arr[12])",
			"mm := map[int]int{}\nmm[X], mm[X+1] = pass2(B, X)\no = append(o, mm)",
			"c1 := make(chan int, 1)\nvar c2 chan int\nselect {\ncase pick(c1, B) <- X:\ncase c2 <- X + B:\n}\no = append(o, <-c1)",
			"c1 := make(chan int, 1)\nc1 <- 5\nvar c2 chan int\nvar arr [200]int\nselect {\ncase arr[X] = <-pick(c1, B):\ncase arr[X+1] = <-c2:\n}\no = append(o, arr[1], arr[11])",
			"for i, v := range mk(X, B) {\nB\no = append(o, i, v, X)\n}", "for i := range X + 2 {\nB\no = append(o, i)\n}", "for i := range X + B - 98 {\no = append(o, i, X)\n}",
			"X -= B", "X *= B", "X |= B", "X <<= uint(B - 99)", "v := X\nv += B + X\no = append(o, v)", "X, X = X+B, X", "sl := make([]int, 200)\nsl[X] += B + X\no = append(o, sl[1], sl[11])",
			"*AX += B", "mv := G{X}.get\nB\no = append(o, mv())", "mv := G{X}.get\no = append(o, mv()+B, X)", "func() {\ndefer func(a int) { o = append(o, a) }(X)\nB\n}()",
			"func() {\ndefer G{X}.rec(&o)\nB\n}()", "func() {\ndefer func() { o = append(o, X) }()\nB\n}()", "pp := &P{}\npp.a, pp.b = pass2(X, B)\no = append(o, *pp)",
			"pp := &P{}\nq := pp\nrepl := func() (int, int) { pp = &P{}; return X, B }\npp.a, pp.b = repl()\no = append(o, *q, *pp)",
		}},
}

func ident(s string) string {
	return strings.NewReplacer(" ", "_", ",", "", "-", "_").Replace(s)
}

func main() {
	skip := map[int]bool{}
	from, to := 0, 1<<30
	for _, a := range os.Args[1:] {
		if v, ok := strings.CutPrefix(a, "-from="); ok {
			from, _ = strconv.Atoi(v)
			continue
		}
		if v, ok := strings.CutPrefix(a, "-to="); ok {
			to, _ = strconv.Atoi(v)
			continue
		}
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
	pre, err := os.ReadFile("pre.go.txt")
	if err != nil {
		panic(err)
	}
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	w.Write(pre)
	for _, t := range types {
		n := ident(t.name)
		fmt.Fprintf(w, "\nvar g_%s %s\n\nfunc bump_%s() %s {\n%s\nreturn %s\n}\n", n, t.T, n, t.T, strings.ReplaceAll(t.mutIn, "$L", "g_"+n), t.ret)
	}
	id := 0
	var ids []int
	var labels []string
	for _, t := range types {
		n := ident(t.name)
		sub := func(s string) string {
			return strings.NewReplacer("$T", t.T, "$V1", t.v1, "$N", n).Replace(s)
		}
		for si, st := range storages {
			emit := func(form string, isStmt bool, fi int) {
				id++
				if strings.Contains(form, "AX") && !st.addr {
					return
				}
				if id < from || id > to || skip[id] {
					return
				}
				mut := strings.ReplaceAll(t.mutIn, "$L", sub(st.lv))
				if st.whole {
					mut = sub(st.lv) + " = " + t.v2
				}
				bcall := "b()"
				repl := strings.NewReplacer("AX2", "keep", "AX", "(&"+sub(st.lv)+")", "X.", sub(st.lv)+".", "X[", sub(st.lv)+"[", "X(", sub(st.lv)+"(", "X", sub(st.read), "B", bcall)
				// X and B are single capitals: protect the identifiers that hold them
				guard := strings.NewReplacer("Arr", "\x01", "Fn", "\x02", "P{", "\x03", "[]P", "\x04", "]P", "\x05", " P\n", "\x06", "P)", "\x07", "ToUpper", "\x08", "Sprint", "\x0e", "Equal", "\x0f", "Repeat", "\x10", "[P]", "\x11", "q P", "\x12", "PANIC", "\x13", "b P", "\x14")
				unguard := strings.NewReplacer("\x01", "Arr", "\x02", "Fn", "\x03", "P{", "\x04", "[]P", "\x05", "]P", "\x06", " P\n", "\x07", "P)", "\x08", "ToUpper", "\x0e", "Sprint", "\x0f", "Equal", "\x10", "Repeat", "\x11", "[P]", "\x12", "q P", "\x13", "PANIC", "\x14", "b P")
				body := unguard.Replace(repl.Replace(guard.Replace(form)))
				fmt.Fprintf(w, "\nfunc u%05d() string {\nvar o []any\ndone := make(chan string, 1)\n_ = done\n", id)
				if st.param {
					fmt.Fprintf(w, "return func(x %s) string {\n", t.T)
				} else {
					fmt.Fprintf(w, "%s\n", sub(st.setup))
				}
				if st.topfn {
					fmt.Fprintf(w, "b := bump_%s\n", n)
				} else {
					fmt.Fprintf(w, "b := func() %s {\n%s\nreturn %s\n}\n", t.T, mut, t.ret)
				}
				fmt.Fprintf(w, "_ = b\n")
				switch {
				case isStmt:
					fmt.Fprintf(w, "%s\n", body)
				case (fi+si)%2 == 0:
					fmt.Fprintf(w, "r := %s\no = append(o, r)\n", body)
				default:
					fmt.Fprintf(w, "o = append(o, %s)\n", body)
				}
				final := sub(st.read)
				switch t.name {
				case "pointer":
					final = "*" + sub(st.lv)
				case "func value":
					final = sub(st.lv) + "()"
				}
				fmt.Fprintf(w, "o = append(o, \"|\", %s)\nreturn fmt.Sprint(o...)\n", final)
				if st.param {
					fmt.Fprintf(w, "}(%s)\n", t.v1)
				}
				fmt.Fprintf(w, "}\n")
				ids = append(ids, id)
				kind := "expr"
				if isStmt {
					kind = "stmt"
				}
				labels = append(labels, fmt.Sprintf("%s %s %d %s", t.name, kind, fi, st.name))
			}
			for fi, f := range t.exprs {
				emit(f, false, fi)
			}
			for fi, f := range t.stmts {
				emit(f, true, fi)
			}
		}
	}
	fmt.Fprintf(w, "\nfunc main() {\n")
	for i, n := range ids {
		fmt.Fprintf(w, "show(%d, %q, u%05d)\n", n, labels[i], n)
	}
	fmt.Fprintf(w, "}\n")
}
