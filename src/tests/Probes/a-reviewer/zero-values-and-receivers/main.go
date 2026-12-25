// gen7 writes a Go program about zero values and receivers: two zero values of a type that holds an array
// must be two values (write one, print both), and a value receiver must not write to its caller.
// usage: gen7 [skipfile] > main.go ; skipfile holds one unit id per line to leave out.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type value struct{ typ, make, sub string }

var values = []value{
	{"[3]int", "[3]int{1, 2, 3}", "[0]"},
	{"S", "S{[3]int{1, 2, 3}, 4}", ".arr[0]"},
	{"[2]P", "[2]P{{1, [2]int{2, 3}}, {4, [2]int{5, 6}}}", "[1].tag[0]"},
	{"N", "N{S{[3]int{1, 2, 3}, 4}, \"n\"}", ".in.arr[2]"},
	{"[2][2]int", "[2][2]int{{1, 2}, {3, 4}}", "[1][0]"},
}

const helpers = `
type W{K} struct {
	v   {V}
	tag string
}
type D{K} {V}

var gz1{K}, gz2{K} {V}
var gzw{K} W{K}
var gza{K} [2]{V}

func mkz{K}() {V} { return {V}{} }
func mkv{K}() {V} {
	var z {V}
	return z
}
func (w W{K}) valMut() {V} {
	w.v{SUB} = 99
	return w.v
}
func (w *W{K}) ptrMut() {V} {
	w.v{SUB} = 99
	return w.v
}
func (w W{K}) valGet() {V}   { return w.v }
func (w *W{K}) ptrGet() *{V} { return &w.v }
func (d D{K}) valMut() D{K} {
	d{SUB} = 99
	return d
}
func (d *D{K}) ptrMut() {
	(*d){SUB} = 99
}
func (d D{K}) String() string { return fmt.Sprint({V}(d)) }

type mut{K} interface{ valMut() {V} }
type pmut{K} interface{ ptrMut() {V} }
`

type pair struct{ name, setup, a, b string }

var pairs = []pair{
	{"var a, b", "var a, b {V}", "a", "b"},
	{"zero array", "var ar [2]{V}", "ar[0]", "ar[1]"},
	{"make slice", "sl := make([]{V}, 2)", "sl[0]", "sl[1]"},
	{"new array", "pa := new([2]{V})", "pa[0]", "pa[1]"},
	{"struct fields", "st := struct{ p, q {V} }{}", "st.p", "st.q"},
	{"map misses", "m := map[string]{V}{}\na := m[\"x\"]\nb := m[\"y\"]", "a", "b"},
	{"map misses comma ok", "m := map[string]{V}{}\na, _ := m[\"x\"]\nb, ok := m[\"y\"]\n_ = ok", "a", "b"},
	{"two zero structs", "var w1, w2 W{K}", "w1.v", "w2.v"},
	{"make slice of structs", "ws := make([]W{K}, 2)", "ws[0].v", "ws[1].v"},
	{"empty literals", "sl := []{V}{{}, {}}", "sl[0]", "sl[1]"},
	{"resliced into capacity", "sl := make([]{V}, 1, 4)\nsl = sl[:2]", "sl[0]", "sl[1]"},
	{"cleared", "sl := []{V}{{NEW}, {NEW}}\nclear(sl)", "sl[0]", "sl[1]"},
	{"one zero stored twice", "var z {V}\nsl := []{V}{z, z}", "sl[0]", "sl[1]"},
	{"one zero stored twice, and itself", "var z {V}\nsl := []{V}{z, z}", "z", "sl[1]"},
	{"closed channel", "ch := make(chan {V})\nclose(ch)\na := <-ch\nb := <-ch", "a", "b"},
	{"closed channel comma ok", "ch := make(chan {V})\nclose(ch)\na, _ := <-ch\nb, ok := <-ch\n_ = ok", "a", "b"},
	{"generic zero", "a, b := zero[{V}](), zero[{V}]()", "a", "b"},
	{"generic var zero", "a, b := zeroVar[{V}](), zeroVar[{V}]()", "a", "b"},
	{"new dereferenced", "a := *new({V})\nb := *new({V})", "a", "b"},
	{"array literal", "ar := [2]{V}{}", "ar[0]", "ar[1]"},
	{"array literal with one element", "ar := [3]{V}{1: {NEW}}", "ar[0]", "ar[2]"},
	{"named result never set", "a, b := func() (r {V}) { return }(), func() (r {V}) { return }()", "a", "b"},
	{"failed assertion", "var i any = 5\na, _ := i.({V})\nb, ok := i.({V})\n_ = ok", "a", "b"},
	{"zero boxes", "b1, b2 := Box[{V}]{}, Box[{V}]{}", "b1.v", "b2.v"},
	{"var boxes", "var b1, b2 Box[{V}]", "b1.v", "b2.v"},
	{"slice of boxes", "bs := make([]Box[{V}], 2)", "bs[0].v", "bs[1].v"},
	{"array of boxes", "var bx [2]Box[{V}]", "bx[0].v", "bx[1].v"},
	{"box copied", "var b1 Box[{V}]\nb2 := b1", "b1.v", "b2.v"},
	{"new boxes", "b1, b2 := new(Box[{V}]), new(Box[{V}])", "b1.v", "b2.v"},
	{"box in a map miss", "m := map[string]Box[{V}]{}\nb1 := m[\"x\"]\nb2 := m[\"y\"]", "b1.v", "b2.v"},
	{"generic pair", "pr := PairT[{V}]{}", "pr.a", "pr.b"},
	{"generic make", "zs := zeros[{V}](2)", "zs[0]", "zs[1]"},
	{"generic stack top", "var st Stack[{V}]\na := st.top()\nb := st.top()", "a", "b"},
	{"generic stack grown", "var st Stack[{V}]\nst.grow(2)", "st.items[0]", "st.items[1]"},
	{"new structs", "pw1, pw2 := new(W{K}), new(W{K})", "pw1.v", "pw2.v"},
	{"map of pointer literals", "mw := map[string]*W{K}{\"a\": {}, \"b\": {}}", "mw[\"a\"].v", "mw[\"b\"].v"},
	{"appended make", "sl := append(make([]{V}, 0), make([]{V}, 2)...)", "sl[0]", "sl[1]"},
	{"copied down", "sl := make([]{V}, 3)\ncopy(sl, sl[1:])", "sl[0]", "sl[1]"},
	{"globals", "", "gz1{K}", "gz2{K}"},
	{"global struct and array", "", "gzw{K}.v", "gza{K}[1]"},
	{"global array", "", "gza{K}[0]", "gza{K}[1]"},
	{"grid", "var gr [2][2]{V}", "gr[0][1]", "gr[1][1]"},
	{"fields of map misses", "mm := map[string]W{K}{}\na := mm[\"x\"].v\nb := mm[\"y\"].v", "a", "b"},
	{"copy of a zero struct", "var opt struct {\nok bool\nv  {V}\n}\ncp := opt", "opt.v", "cp.v"},
	{"appended copy of a zero", "sl := make([]{V}, 2)\nsl = append(sl, sl[0])", "sl[0]", "sl[2]"},
	{"copy of a zero var", "var a {V}\nb := a", "a", "b"},
	{"field read twice", "var w W{K}\na := w.v\nb := w.v", "a", "b"},
	{"field read, and itself", "var w W{K}\na := w.v", "a", "w.v"},
	{"new, and a copy", "x := new({V})\ny := *x", "(*x)", "y"},
	{"range over a zero array", "var ar [2]{V}\nvar a, b {V}\nfor i, e := range ar {\nif i == 0 {\na = e\n} else {\nb = e\n}\n}", "a", "b"},
	{"range value, and the element", "var ar [2]{V}\nvar a {V}\nfor _, e := range ar {\na = e\n}", "a", "ar[1]"},
	{"zero array copied", "ar := [2]{V}{}\ncp := ar", "ar[0]", "cp[0]"},
	{"results of a function", "a, b := mkz{K}(), mkz{K}()", "a", "b"},
	{"results of a var function", "a, b := mkv{K}(), mkv{K}()", "a", "b"},
	{"embedded", "var e1, e2 struct {\nW{K}\nn int\n}", "e1.v", "e2.v"},
	{"zero put in a map twice", "m := map[string]{V}{}\nvar z {V}\nm[\"a\"] = z\nm[\"b\"] = z\na := m[\"a\"]\nb := m[\"b\"]", "a", "b"},
	{"slice made in a slice", "sl := make([]{V}, 0, 2)[:2]", "sl[0]", "sl[1]"},
	{"slice of slices", "ss := make([][]{V}, 2)\nss[0] = make([]{V}, 1)\nss[1] = make([]{V}, 1)", "ss[0][0]", "ss[1][0]"},
	{"zero struct literal fields", "w1 := W{K}{tag: \"a\"}\nw2 := W{K}{tag: \"b\"}", "w1.v", "w2.v"},
	{"slice of struct literals", "ws := []W{K}{{tag: \"a\"}, {tag: \"b\"}}", "ws[0].v", "ws[1].v"},
	{"defined type", "var a, b D{K}", "a", "b"},
	{"defined type in a slice", "ds := make([]D{K}, 2)", "ds[0]", "ds[1]"},
	{"interface holding zeros", "var z {V}\nvar i1, i2 any = z, z\na := i1.({V})\nb := i2.({V})", "a", "b"},
	{"loop declares a fresh zero", "var keep []*{V}\nfor i := 0; i < 2; i++ {\nvar z {V}\nkeep = append(keep, &z)\n}", "(*keep[0])", "(*keep[1])"},
	{"loop variable zero", "var keep []*{V}\nfor i := 0; i < 2; i++ {\nz := *new({V})\nkeep = append(keep, &z)\n}", "(*keep[0])", "(*keep[1])"},
	{"function called twice declares a zero", "f := func() *{V} {\nvar z {V}\nreturn &z\n}\npa, pb := f(), f()", "(*pa)", "(*pb)"},
}

type recv struct{ name, body string }

// receiver units: {NEW} values behind a W or D; each prints what the caller sees
var recvs = []recv{
	{"value receiver on a variable", "w := W{K}{v: {NEW}}\ngot := w.valMut()\nshow(@, L, w.v, got)"},
	{"value receiver through a pointer", "w := &W{K}{v: {NEW}}\ngot := w.valMut()\nshow(@, L, w.v, got)"},
	{"value receiver on a slice element", "ws := []W{K}{{v: {NEW}}}\ngot := ws[0].valMut()\nshow(@, L, ws[0].v, got)"},
	{"value receiver on a map element", "mw := map[string]W{K}{\"k\": {v: {NEW}}}\ngot := mw[\"k\"].valMut()\nshow(@, L, mw, got)"},
	{"value receiver on a field", "o := struct{ w W{K} }{W{K}{v: {NEW}}}\ngot := o.w.valMut()\nshow(@, L, o.w.v, got)"},
	{"value receiver through an interface", "w := W{K}{v: {NEW}}\nvar i mut{K} = w\ngot := i.valMut()\ngot2 := i.valMut()\nshow(@, L, w.v, got, got2, i)"},
	{"value receiver through an interface holding a pointer", "w := &W{K}{v: {NEW}}\nvar i mut{K} = w\ngot := i.valMut()\nshow(@, L, w.v, got)"},
	{"value receiver method value", "w := W{K}{v: {NEW}}\nf := w.valMut\nw.v{SUB} = 77\ngot := f()\nshow(@, L, w.v, got)"},
	{"value receiver method expression", "w := W{K}{v: {NEW}}\ngot := W{K}.valMut(w)\ngot2 := (*W{K}).valMut(&w)\nshow(@, L, w.v, got, got2)"},
	{"value receiver on a result", "w := W{K}{v: {NEW}}\ngot := func() W{K} { return w }().valMut()\nshow(@, L, w.v, got)"},
	{"value receiver on a range value", "ws := []W{K}{{v: {NEW}}, {v: {NEW}}}\nvar got []{V}\nfor _, e := range ws {\ngot = append(got, e.valMut())\n}\nshow(@, L, ws, got)"},
	{"value receiver promoted", "e := struct {\nW{K}\nn int\n}{W{K}: W{K}{v: {NEW}}}\ngot := e.valMut()\nshow(@, L, e.v, got)"},
	{"value receiver in a defer and a goroutine", "w := W{K}{v: {NEW}}\nfunc() {\ndefer w.valMut()\n}()\ndone := make(chan {V})\ngo func() { done <- w.valMut() }()\ngot := <-done\nshow(@, L, w.v, got)"},
	{"pointer receiver on a variable", "w := W{K}{v: {NEW}}\ngot := w.ptrMut()\ngot{SUB} = 55\nshow(@, L, w.v, got)"},
	{"pointer receiver on a slice element", "ws := []W{K}{{v: {NEW}}}\ngot := ws[0].ptrMut()\nshow(@, L, ws[0].v, got)"},
	{"pointer receiver on an array element", "wa := [2]W{K}{{v: {NEW}}, {v: {NEW}}}\ngot := wa[1].ptrMut()\nshow(@, L, wa, got)"},
	{"pointer receiver on a field", "o := struct{ w W{K} }{W{K}{v: {NEW}}}\ngot := o.w.ptrMut()\nshow(@, L, o.w.v, got)"},
	{"pointer receiver on a range value", "ws := []W{K}{{v: {NEW}}, {v: {NEW}}}\nfor _, e := range ws {\ne.ptrMut()\n}\nbefore := fmt.Sprint(ws)\nfor i := range ws {\nws[i].ptrMut()\n}\nshow(@, L, before, ws)"},
	{"pointer receiver through an interface", "w := W{K}{v: {NEW}}\nvar i pmut{K} = &w\ngot := i.ptrMut()\nshow(@, L, w.v, got)"},
	{"pointer receiver method value", "w := W{K}{v: {NEW}}\nf := w.ptrMut\nw.v{SUB} = 77\ngot := f()\nshow(@, L, w.v, got)"},
	{"pointer receiver promoted", "e := struct {\nW{K}\nn int\n}{W{K}: W{K}{v: {NEW}}}\ngot := e.ptrMut()\nshow(@, L, e.v, got)"},
	{"pointer receiver on a map of pointers", "mp := map[string]*W{K}{\"k\": {v: {NEW}}}\ngot := mp[\"k\"].ptrMut()\nshow(@, L, mp[\"k\"].v, got)"},
	{"getter returns a copy, pointer getter shares", "w := W{K}{v: {NEW}}\na := w.valGet()\na{SUB} = 99\np := w.ptrGet()\n(*p){SUB} = 55\nb := *w.ptrGet()\nb{SUB} = 44\nshow(@, L, w.v, a, *p, b)"},
	{"defined type value receiver", "d := D{K}({NEW})\ngot := d.valMut()\nshow(@, L, d, got)"},
	{"defined type pointer receiver", "d := D{K}({NEW})\nd.ptrMut()\ncp := d\ncp{SUB} = 11\nshow(@, L, d, cp)"},
	{"defined type in a slice and a map", "ds := []D{K}{D{K}({NEW})}\ngot := ds[0].valMut()\nds[0].ptrMut()\nmd := map[string]D{K}{\"k\": D{K}({NEW})}\ngot2 := md[\"k\"].valMut()\nshow(@, L, ds, got, md, got2)"},
	{"defined type through Stringer", "d := D{K}({NEW})\nvar st fmt.Stringer = d\nd{SUB} = 99\nshow(@, L, d, st, fmt.Sprint(st) == fmt.Sprint(d))"},
	{"conversion to the defined type copies", "x := {NEW}\nd := D{K}(x)\nd{SUB} = 99\ny := {V}(d)\ny{SUB} = 55\nshow(@, L, x, d, y)"},
	{"generic over the value", "x := {NEW}\ny := setVia(x, func(p *{V}) { (*p){SUB} = 99 })\na, b := swap(x, y)\na{SUB} = 11\nshow(@, L, x, y, a, b)"},
	{"struct compare after a value receiver call", "w := W{K}{v: {NEW}}\ncp := w\nw.valMut()\nsame := w == cp\nw.ptrMut()\nshow(@, L, same, w == cp)"},
}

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
	out.WriteString(`package main

import "fmt"

type P struct {
	x   int
	tag [2]int
}
type S struct {
	arr [3]int
	n   int
}
type N struct {
	in   S
	name string
}
type Box[T any] struct{ v T }
type PairT[T any] struct{ a, b T }
type Stack[T any] struct{ items []T }

func (s Stack[T]) top() (z T) {
	if len(s.items) > 0 {
		return s.items[len(s.items)-1]
	}
	return
}
func (s *Stack[T]) grow(n int) {
	var z T
	for i := 0; i < n; i++ {
		s.items = append(s.items, z)
	}
}
func zero[T any]() (z T) { return }
func zeroVar[T any]() T {
	var z T
	return z
}
func zeros[T any](n int) []T { return make([]T, n) }
func setVia[T any](x T, f func(*T)) T {
	f(&x)
	return x
}
func swap[T any](a, b T) (T, T) { return b, a }
func show(id int, label string, xs ...any) {
	fmt.Printf("%05d %s |", id, label)
	for _, x := range xs {
		fmt.Printf(" %v", x)
	}
	fmt.Println()
}
func guard(id int, label string) {
	if r := recover(); r != nil {
		fmt.Printf("%05d %s | PANIC %v\n", id, label, r)
	}
}
`)
	fill := func(text string, k int, v value) string {
		text = strings.ReplaceAll(text, "{V}", v.typ)
		text = strings.ReplaceAll(text, "{NEW}", v.make)
		text = strings.ReplaceAll(text, "{SUB}", v.sub)
		return strings.ReplaceAll(text, "{K}", fmt.Sprint(k))
	}
	for k, v := range values {
		out.WriteString(fill(helpers, k, v))
	}
	id := 0
	var calls []string
	emit := func(label, body string) {
		id++
		if skip[id] {
			return
		}
		l := fmt.Sprintf("%q", label)
		body = strings.ReplaceAll(strings.ReplaceAll(body, "@", fmt.Sprint(id)), ", L,", ", "+l+",")
		fmt.Fprintf(&out, "\nfunc u%d() {\n\tdefer guard(%d, %s)\n%s\n}\n", id, id, l, body)
		calls = append(calls, fmt.Sprintf("u%d", id))
	}
	for k, v := range values {
		for _, p := range pairs {
			body := p.setup + "\n" + p.a + "{SUB} = 99\none := fmt.Sprint(" + p.a + ", \" / \", " + p.b + ")\n" + p.b + "{SUB} = 77\nshow(@, L, one, \"//\", " + p.a + ", \"/\", " + p.b + ")"
			emit(v.typ+" zero: "+p.name, fill(strings.TrimPrefix(body, "\n"), k, v))
		}
		for _, r := range recvs {
			emit(v.typ+" "+r.name, fill(r.body, k, v))
		}
	}
	out.WriteString("\nfunc main() {\n")
	for _, c := range calls {
		out.WriteString("\t" + c + "()\n")
	}
	out.WriteString("}\n")
	fmt.Print(out.String())
	fmt.Fprintln(os.Stderr, "units:", id, "written:", len(calls))
}
