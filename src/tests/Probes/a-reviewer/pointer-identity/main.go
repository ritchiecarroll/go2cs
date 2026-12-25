// gen11 writes a Go program about pointer identity: every addressable place that holds a value with an array
// inside, crossed with every pair of ways to make a pointer to one spot in it (the whole value, the inner array,
// one int). Each unit prints == at the call site, == as interfaces, and how many keys the pair makes in
// map[any]bool, map[*T]int, a struct-keyed map, map[unsafe.Pointer]bool and sync.Map. In Go a pair for one spot is
// equal and one key everywhere; the last units of each group pair a spot with its neighbour, which is not.
// usage: gen11 [skipfile] > main.go ; skipfile holds one unit id per line to leave out.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type value struct {
	k, typ, make, inner string
	n, idx, other       int
}

var values = []value{
	{"A", "[3]int", "[3]int{1, 2, 3}", "", 3, 1, 2},
	{"S", "S", "S{[3]int{1, 2, 3}, 4}", ".arr", 3, 1, 0},
	{"N", "N", "N{7, S{[3]int{1, 2, 3}, 4}}", ".in.arr", 3, 2, 1},
	{"M", "[2][2]int", "[2][2]int{{1, 2}, {3, 4}}", "[1]", 2, 1, 0},
	{"P", "[2]P", "[2]P{{1, [2]int{2, 3}}, {4, [2]int{5, 6}}}", "[1].tag", 2, 0, 1},
}

type place struct{ name, setup, expr string }

var places = []place{
	{"local", "x := {NEW}", "x"},
	{"global", "g{K} = {NEW}", "g{K}"},
	{"field", "w := W{K}{v: {NEW}}", "w.v"},
	{"field through pointer", "pw := &W{K}{v: {NEW}}", "pw.v"},
	{"slice element", "sl := []{V}{{NEW}, {NEW}}", "sl[1]"},
	{"array element", "ar := [2]{V}{{NEW}, {NEW}}", "ar[1]"},
	{"dereference", "x := {NEW}\np0 := &x", "(*p0)"},
	{"field of slice element", "ws := []W{K}{{v: {NEW}}}", "ws[0].v"},
	{"element of pointer to array", "pa := &[2]{V}{{NEW}, {NEW}}", "pa[0]"},
	{"captured local", "x := {NEW}\nkeep = func() { _ = x }", "x"},
}

// {PL} the place, {IN} the inner array, {I} the index, {J} the neighbour's index, {N} the inner length, {V} the type
var whole = []string{
	"&{PL}",
	"idp(&{PL})",
	"func() *{V} { return &{PL} }()",
	"(*{V})(unsafe.Pointer(&{PL}))",
	"any(&{PL}).(*{V})",
	"[]*{V}{&{PL}}[0]",
	"Hold[{V}]{&{PL}}.p",
}

var inner = []string{
	"&{IN}",
	"(*[{N}]int)({IN}[:])",
	"(*[{N}]int)(unsafe.Pointer(&{IN}))",
	"(*[{N}]int)(unsafe.Pointer(&{IN}[0]))",
	"idp(&{IN})",
	"(*[{N}]int)(unsafe.Pointer(unsafe.SliceData({IN}[:])))",
}

var elem = []string{
	"&{IN}[{I}]",
	"&(&{IN})[{I}]",
	"&{IN}[:][{I}]",
	"(*int)(unsafe.Pointer(&{IN}[{I}]))",
	"(*int)(unsafe.Add(unsafe.Pointer(&{IN}), {I}*8))",
	"(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&{IN})) + {I}*8))",
	"&unsafe.Slice(&{IN}[0], {N})[{I}]",
	"&(*[{N}]int)({IN}[:])[{I}]",
	"idp(&{IN}[{I}])",
	"&unsafe.Slice(unsafe.SliceData({IN}[:]), {N})[{I}]",
	"(*int)(unsafe.Add(unsafe.Pointer(&{IN}[0]), {I}*8))",
	"(*int)(unsafe.Add(unsafe.Pointer(&{IN}[{J}]), ({I}-{J})*8))",
	"&{IN}[{I}:][:1][0]",
}

const head = `package main

import (
	"fmt"
	"sync"
	"unsafe"
)

type P struct {
	id  int
	tag [2]int
}

type S struct {
	arr [3]int
	n   int
}

type N struct {
	n  int
	in S
}

type Hold[T any] struct{ p *T }

var keep func()

func idp[T any](p *T) *T { return p }

func wr(p, q *int) bool {
	old := *q
	*p = old + 1
	ok := *q == old+1
	*p = old
	return ok
}

func same[T any](id int, label string, p, q *T, ceq, ieq, alias bool) {
	ma := map[any]bool{}
	ma[p] = true
	ma[q] = true
	mt := map[*T]int{}
	mt[p]++
	mt[q]++
	var sm sync.Map
	sm.Store(p, 1)
	_, found := sm.Load(q)
	type key struct {
		p *T
		n int
	}
	mk := map[key]bool{}
	mk[key{p, 1}] = true
	mk[key{q, 1}] = true
	mu := map[unsafe.Pointer]bool{unsafe.Pointer(p): true}
	mu[unsafe.Pointer(q)] = true
	var ip, iq any = p, q
	fmt.Printf("%05d %s | %v %v %v %v %v | %d %d %v %d %d | %v %v\n", id, label, ceq, ieq, p == q, ip == iq, alias, len(ma), len(mt), found, len(mk), len(mu),
		unsafe.Pointer(p) == unsafe.Pointer(q), uintptr(unsafe.Pointer(p)) == uintptr(unsafe.Pointer(q)))
}
`

const helpers = `
var g{K} = {NEW}

type W{K} struct {
	tag string
	v   {V}
}
`

func main() {
	skip := map[int]bool{}
	for _, a := range os.Args[1:] {
		if f, err := os.Open(a); err == nil {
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
	out.WriteString(head)
	for _, v := range values {
		out.WriteString(strings.NewReplacer("{K}", v.k, "{V}", v.typ, "{NEW}", v.make).Replace(helpers))
	}
	id := 0
	var calls []string
	unit := func(v value, pl place, label, typ, f1, f2 string, isInt bool, place2 string) {
		id++
		if skip[id] {
			return
		}
		rep := func(s, in string) string {
			return strings.NewReplacer("{PL}", in, "{IN}", in+v.inner, "{I}", fmt.Sprint(v.idx), "{J}", fmt.Sprint(v.other), "{N}", fmt.Sprint(v.n), "{V}", v.typ).Replace(s)
		}
		setup := strings.NewReplacer("{K}", v.k, "{V}", v.typ, "{NEW}", v.make).Replace(pl.setup)
		expr := strings.ReplaceAll(pl.expr, "{K}", v.k)
		alias := "true"
		if isInt {
			alias = "wr(p, q)"
		}
		fmt.Fprintf(&out, "\nfunc u%05d() {\n%s\n\tp := %s\n\tq := %s\n\tsame(%d, %q, p, q, p == q, any(p) == any(q), %s)\n}\n",
			id, setup, rep(f1, expr), rep(f2, place2), id, v.typ+" "+pl.name+" "+label+" "+typ, alias)
		calls = append(calls, fmt.Sprintf("u%05d()", id))
	}
	for _, v := range values {
		for _, pl := range places {
			expr := strings.ReplaceAll(pl.expr, "{K}", v.k)
			groups := []struct {
				name  string
				forms []string
				isInt bool
			}{{"whole", whole, false}, {"inner", inner, false}, {"elem", elem, true}}
			for _, g := range groups {
				if g.name == "inner" && v.inner == "" {
					// the whole value is the inner array: pair every whole form with every inner form
					for i, f1 := range whole {
						for j, f2 := range inner {
							unit(v, pl, fmt.Sprintf("w%d i%d", i, j), "whole-inner", f1, f2, false, expr)
						}
					}
				}
				for i, f1 := range g.forms {
					for j := i; j < len(g.forms); j++ {
						unit(v, pl, fmt.Sprintf("%d %d", i, j), g.name, f1, g.forms[j], g.isInt, expr)
					}
				}
				if g.name == "elem" {
					// not the same spot: the neighbouring element
					for i, f1 := range g.forms {
						unit(v, pl, fmt.Sprintf("%d neighbour", i), "elem-other", f1, "&{IN}[{J}]", true, expr)
					}
				}
			}
		}
	}
	out.WriteString("\nfunc main() {\n")
	for _, c := range calls {
		out.WriteString("\t" + c + "\n")
	}
	out.WriteString("\tfixed()\n}\n")
	fmt.Print(out.String())
}
