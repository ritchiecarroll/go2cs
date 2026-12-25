// gen3 writes a Go program about copies and sharing: values that hold arrays, moved through every way
// Go copies a value, with one side changed afterwards and both printed.
// usage: gen3 [skipfile] > main.go ; skipfile holds one unit id per line to leave out.
package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type value struct{ typ, make, mut string }

var values = []value{
	{"[3]int", "[3]int{1, 2, 3}", "%s[0] = 99"},
	{"A3", "A3{1, 2, 3}", "%s[2] = 99"},
	{"S", "S{[3]int{1, 2, 3}, 4}", "%s.arr[0] = 99"},
	{"[2]P", "[2]P{{1, [2]int{2, 3}}, {4, [2]int{5, 6}}}", "%s[1].tag[0] = 99"},
	{"[2][2]int", "[2][2]int{{1, 2}, {3, 4}}", "%s[1][0] = 99"},
	{"N", "N{S{[3]int{1, 2, 3}, 4}, \"n\"}", "%s.in.arr[2] = 99"},
	{"Q", "Q{[2]P{{1, [2]int{2, 3}}, {4, [2]int{5, 6}}}, \"q\"}", "%s.ps[0].tag[1] = 99"},
	{"[2]S", "[2]S{{[3]int{1, 2, 3}, 4}, {[3]int{5, 6, 7}, 8}}", "%s[0].arr[1] = 99"},
	{"E", "E{S{[3]int{1, 2, 3}, 4}, 5}", "%s.arr[1] = 99"},
}

// helpers every value type gets; {K} is its number
const helpers = `
var g{K} = {NEW}

type W{K} struct {
	v   {V}
	tag string
}
type H{K} struct{ v {V} }

func (h *H{K}) get() {V}   { return h.v }
func (h H{K}) val() {V}    { return h.v }
func (h *H{K}) set(v {V})  { h.v = v }
func (h *H{K}) bare() (r {V}) {
	r = h.v
	{M:h.v}
	return
}
func take{K}(v {V}) {V} {
	{M:v}
	return v
}
func keep{K}(v {V}) {V} { return v }
func give{K}() {V}      { return g{K} }
func named{K}() (r {V}) {
	r = g{K}
	return
}
func namedMut{K}() (r {V}) {
	r = g{K}
	{M:r}
	return
}
func two{K}() ({V}, {V}) { return g{K}, g{K} }
func va{K}(vs ...{V}) {V} {
	{M:vs[0]}
	return vs[0]
}
func ptr{K}(p *{V}) {
	{M:(*p)}
}
func deferred{K}() (out string) {
	src := {NEW}
	defer func(v {V}) { out = fmt.Sprint(v, src) }(src)
	{M:src}
	return ""
}
func retParam{K}(v {V}) (r {V}) {
	r = v
	{M:v}
	return
}
func retDefer{K}() (r {V}) {
	defer func() {
		{M:r}
	}()
	r = {NEW}
	return r
}
func local{K}() ({V}, *{V}) {
	x := {NEW}
	return x, &x
}
`

var templates = []struct{ name, body string }{
	{"assign", "src := {NEW}\nvar dst {V}\ndst = src\n{M:dst}\nshow(@, L, src, dst, src == dst)"},
	{"define", "src := {NEW}\ndst := src\n{M:src}\nshow(@, L, src, dst)"},
	{"pair define", "src := {NEW}\na, b := src, src\n{M:a}\nshow(@, L, src, a, b)"},
	{"swap", "a, b := {NEW}, {NEW}\n{M:a}\na, b = b, a\n{M:a}\nshow(@, L, a, b)"},
	{"var pair", "src := {NEW}\nvar a, b = src, src\n{M:b}\nshow(@, L, src, a, b)"},
	{"argument", "src := {NEW}\ngot := take{K}(src)\nshow(@, L, src, got)"},
	{"result of a global", "g{K} = {NEW}\ngot := give{K}()\n{M:got}\nshow(@, L, g{K}, got)"},
	{"named result", "g{K} = {NEW}\ngot := named{K}()\n{M:got}\ngot2 := namedMut{K}()\nshow(@, L, g{K}, got, got2)"},
	{"two results", "g{K} = {NEW}\na, b := two{K}()\n{M:a}\nshow(@, L, g{K}, a, b)"},
	{"method result of a field", "h := &H{K}{{NEW}}\ngot := h.get()\n{M:got}\ngot2 := h.val()\n{M:got2}\nshow(@, L, h.v, got, got2)"},
	{"method stores its argument", "h := &H{K}{}\nsrc := {NEW}\nh.set(src)\n{M:src}\nshow(@, L, h.v, src)"},
	{"bare return of a field", "h := &H{K}{{NEW}}\ngot := h.bare()\nshow(@, L, h.v, got)"},
	{"bare return of a parameter", "src := {NEW}\ngot := retParam{K}(src)\nshow(@, L, src, got, retDefer{K}())"},
	{"range slice value", "sl := []{V}{{NEW}, {NEW}}\nfor _, e := range sl {\n{M:e}\n_ = e\n}\nout := []{V}{}\nfor i, e := range sl {\n{M:sl[i]}\nout = append(out, e)\n}\nshow(@, L, sl, out)"},
	{"range array value", "arr := [2]{V}{{NEW}, {NEW}}\nout := []{V}{}\nfor _, e := range arr {\n{M:arr[1]}\nout = append(out, e)\n}\nshow(@, L, arr, out)"},
	{"range array pointer", "arr := [2]{V}{{NEW}, {NEW}}\nout := []{V}{}\nfor _, e := range &arr {\n{M:arr[1]}\nout = append(out, e)\n}\nshow(@, L, arr, out)"},
	{"range array sliced", "arr := [2]{V}{{NEW}, {NEW}}\nout := []{V}{}\nfor _, e := range arr[:] {\n{M:arr[1]}\nout = append(out, e)\n}\nshow(@, L, arr, out)"},
	{"range map value", "m := map[string]{V}{\"k\": {NEW}}\nvar seen {V}\nfor _, e := range m {\n{M:e}\nseen = e\n}\nshow(@, L, m, seen)"},
	{"struct literal", "src := {NEW}\nw := W{K}{v: src, tag: \"w\"}\npw := &W{K}{src, \"p\"}\n{M:src}\nshow(@, L, src, w, pw.v)"},
	{"slice, array and map literals", "src := {NEW}\nsl := []{V}{src, src}\nar := [2]{V}{src}\nm := map[string]{V}{\"k\": src}\n{M:src}\n{M:sl[0]}\nshow(@, L, src, sl, ar, m)"},
	{"closure reads the variable", "src := {NEW}\nf := func() {V} { return src }\n{M:src}\ngot := f()\n{M:got}\nshow(@, L, src, got, f())"},
	{"closure writes its capture", "src := {NEW}\nc := src\nf := func() {\n{M:c}\n}\nf()\nshow(@, L, src, c)"},
	{"defer argument", "show(@, L, deferred{K}())"},
	{"go argument", "src := {NEW}\ndone := make(chan {V})\ngo func(v {V}) { done <- v }(src)\n{M:src}\nshow(@, L, src, <-done)"},
	{"append", "src := {NEW}\nsl := append([]{V}(nil), src)\n{M:src}\nsl = append(sl, sl[0])\n{M:sl[1]}\nshow(@, L, src, sl)"},
	{"copy", "src := []{V}{{NEW}}\ndst := make([]{V}, 1)\ncopy(dst, src)\n{M:src[0]}\nshow(@, L, src, dst)"},
	{"append spread", "a := []{V}{{NEW}}\nb := append([]{V}{}, a...)\n{M:a[0]}\nshow(@, L, a, b)"},
	{"slice element out and in", "sl := []{V}{{NEW}}\ndst := sl[0]\n{M:dst}\nsrc := {NEW}\nsl = append(sl, src)\nsl[0] = src\n{M:src}\nshow(@, L, sl, dst, src)"},
	{"map element out and in", "m := map[string]{V}{}\nsrc := {NEW}\nm[\"k\"] = src\n{M:src}\ndst := m[\"k\"]\n{M:dst}\nshow(@, L, m, src, dst)"},
	{"map comma ok", "m := map[string]{V}{\"k\": {NEW}}\nv, ok := m[\"k\"]\n{M:v}\nz, ok2 := m[\"none\"]\n{M:z}\nshow(@, L, m, v, ok, z, ok2, m[\"none\"])"},
	{"map comma ok into existing variables", "m := map[string]{V}{\"k\": {NEW}}\nvar v {V}\nvar ok bool\nv, ok = m[\"k\"]\n{M:v}\nw := m[\"k\"]\nv, ok = m[\"none\"]\nshow(@, L, m, v, ok, w)"},
	{"pointer dereference", "src := {NEW}\np := &src\ndst := *p\n{M:(*p)}\nfirst := fmt.Sprint(src, dst)\n*p = dst\n{M:dst}\nshow(@, L, first, src, dst)"},
	{"pointer parameter", "src := {NEW}\ncp := src\nptr{K}(&src)\nshow(@, L, src, cp)"},
	{"field out, struct copied", "w := W{K}{v: {NEW}}\ndst := w.v\n{M:dst}\nw2 := w\n{M:w2.v}\nshow(@, L, w, dst, w2)"},
	{"array of structs copied", "a := [2]W{K}{{v: {NEW}}, {v: {NEW}}}\nb := a\n{M:b[1].v}\nc := a[0]\n{M:c.v}\nshow(@, L, a, b, c)"},
	{"channel", "ch := make(chan {V}, 2)\nsrc := {NEW}\nch <- src\n{M:src}\ngot := <-ch\n{M:got}\nch <- got\n{M:got}\ngot2, ok := <-ch\nshow(@, L, src, got, got2, ok)"},
	{"select", "ch := make(chan {V}, 1)\nsrc := {NEW}\nselect {\ncase ch <- src:\n}\n{M:src}\nvar got {V}\nselect {\ncase got = <-ch:\n}\nshow(@, L, src, got)"},
	{"interface", "src := {NEW}\nvar i any = src\n{M:src}\ngot := i.({V})\n{M:got}\ni2 := i\nshowT(@, L, src, i, got, i2, i == i2, i == any(src))"},
	{"interface comma ok and type switch", "var i any = {NEW}\nv, ok := i.({V})\n{M:v}\nswitch t := i.(type) {\ncase {V}:\n{M:t}\n_ = t\n}\nshowT(@, L, i, v, ok)"},
	{"slice of interfaces", "src := {NEW}\nis := []any{src, src}\n{M:src}\nshowT(@, L, src, is[0], is[1], is[0] == is[1])"},
	{"variadic", "src := {NEW}\ngot := va{K}(src)\nsl := []{V}{{NEW}}\ngot2 := va{K}(sl...)\nshow(@, L, src, got, sl, got2)"},
	{"generic function and type", "src := {NEW}\ndst := id(src)\n{M:src}\nb := Box[{V}]{dst}\nc := b\n{M:c.v}\nshow(@, L, src, dst, b, c, pick(true, src, dst))"},
	{"array of them", "var grid [2]{V}\ngrid[0] = {NEW}\ngrid[1] = grid[0]\n{M:grid[0]}\nh := grid\n{M:h[1]}\nshow(@, L, grid, h)"},
	{"map key", "src := {NEW}\nm := map[{V}]string{src: \"a\"}\n{M:src}\nm[src] = \"b\"\nshow(@, L, len(m), m[{NEW}], m[src])"},
	{"loop variable in closures", "var fs []func() {V}\nfor i := 0; i < 2; i++ {\ne := {NEW}\nfs = append(fs, func() {V} { return e })\nif i == 0 {\n{M:e}\n}\n}\nshow(@, L, fs[0](), fs[1]())"},
	{"compare after copy", "a := {NEW}\nb := a\nsame := a == b\n{M:b}\nshow(@, L, same, a == b, a != b, a == {NEW})"},
	{"result stored straight into a field and an element", "g{K} = {NEW}\nvar w W{K}\nw.v = give{K}()\n{M:w.v}\nsl := make([]{V}, 1)\nsl[0] = give{K}()\n{M:sl[0]}\nm := map[int]{V}{}\nm[1] = give{K}()\nshow(@, L, g{K}, w, sl, m)"},
	{"literal from a field of another", "a := W{K}{v: {NEW}}\nb := W{K}{v: a.v}\n{M:a.v}\nc := []W{K}{a, b}\n{M:c[0].v}\nshow(@, L, a, b, c)"},
	{"method value binds a copy", "h := H{K}{{NEW}}\nf := h.val\n{M:h.v}\nshow(@, L, h.v, f())"},
	{"elements swapped", "sl := []{V}{{NEW}, {NEW}}\n{M:sl[0]}\nsl[0], sl[1] = sl[1], sl[0]\n{M:sl[0]}\nm := map[string]{V}{\"a\": sl[0], \"b\": sl[1]}\nm[\"a\"], m[\"b\"] = m[\"b\"], m[\"a\"]\nshow(@, L, sl, m)"},
	{"local returned beside its address", "v, p := local{K}()\n{M:(*p)}\nshow(@, L, v, *p)"},
	{"call inside a call", "src := {NEW}\nshow(@, L, keep{K}(take{K}(src)), src, take{K}(keep{K}(src)))"},
	{"struct holding a pointer", "src := {NEW}\ntype hp struct{ p *{V} }\na := hp{&src}\nb := a\n{M:(*b.p)}\nshow(@, L, src, *a.p)"},
	{"copy then cross assign in a loop", "arr := [2]{V}{{NEW}, {NEW}}\n{M:arr[0]}\ncp := arr\nfor i := range arr {\narr[i] = cp[1-i]\n{M:cp[i]}\n}\nshow(@, L, arr, cp)"},
	{"switch on the value", "src := {NEW}\nr := \"\"\nswitch src {\ncase {NEW}:\nr = \"same\"\ndefault:\nr = \"other\"\n}\n{M:src}\nswitch src {\ncase {NEW}:\nr += \" same\"\ndefault:\nr += \" other\"\n}\nshow(@, L, r)"},
	{"function literal parameter and result", "f := func(v {V}) {V} {\n{M:v}\nreturn v\n}\nsrc := {NEW}\ngot := f(src)\nshow(@, L, src, got)"},
	{"map of slices of them", "m := map[string][]{V}{\"k\": {{NEW}}}\ne := m[\"k\"][0]\n{M:e}\n{M:m[\"k\"][0]}\ncp := m[\"k\"][0]\n{M:cp}\nshow(@, L, m, e, cp)"},
	{"pointer to an element, then the slice grows", "sl := make([]{V}, 1, 1)\nsl[0] = {NEW}\np := &sl[0]\nsl = append(sl, {NEW})\n{M:(*p)}\nshow(@, L, sl, *p)"},
	{"struct in a map replaced whole", "m := map[string]W{K}{\"k\": {v: {NEW}}}\nw := m[\"k\"]\n{M:w.v}\nbefore := fmt.Sprint(m)\nm[\"k\"] = w\n{M:w.v}\nshow(@, L, before, m, w)"},
	{"channel of structs holding them", "ch := make(chan W{K}, 1)\nw := W{K}{v: {NEW}}\nch <- w\n{M:w.v}\ngot := <-ch\nshow(@, L, w, got)"},
	{"interface holding a struct holding them", "w := W{K}{v: {NEW}}\nvar i any = w\n{M:w.v}\nj := i.(W{K})\n{M:j.v}\nshowT(@, L, w, i, j)"},
	{"pointer in an interface shares", "src := {NEW}\nvar i any = &src\n{M:src}\np := i.(*{V})\n{M:(*p)}\nshow(@, L, src, *p, p == &src)"},
	{"array of pointers copied", "src := {NEW}\na := [2]*{V}{&src, &src}\nb := a\n{M:(*b[0])}\nshow(@, L, src, *a[1], a == b)"},
	{"assign from a function result twice", "g{K} = {NEW}\na := give{K}()\nb := give{K}()\n{M:a}\nshow(@, L, a, b, g{K}, a == b)"},
	{"new and assign through it", "p := new({V})\n*p = {NEW}\nq := p\ncp := *q\n{M:(*q)}\nshow(@, L, *p, cp)"},
}

var mut = regexp.MustCompile(`\{M:([^}]+)\}`)

func fill(text string, k int, v value) string {
	text = mut.ReplaceAllStringFunc(text, func(m string) string { return fmt.Sprintf(v.mut, mut.FindStringSubmatch(m)[1]) })
	text = strings.ReplaceAll(text, "{V}", v.typ)
	text = strings.ReplaceAll(text, "{NEW}", v.make)
	return strings.ReplaceAll(text, "{K}", fmt.Sprint(k))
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

import "fmt"

type A3 [3]int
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
type Q struct {
	ps [2]P
	s  string
}
type E struct {
	S
	k int
}
type Box[T any] struct{ v T }

func id[T any](x T) T { return x }
func pick[T any](first bool, a, b T) T {
	if first {
		return a
	}
	return b
}
func show(id int, label string, xs ...any) {
	fmt.Printf("%05d %s |", id, label)
	for _, x := range xs {
		fmt.Printf(" %v", x)
	}
	fmt.Println()
}
func showT(id int, label string, xs ...any) {
	fmt.Printf("%05d %s |", id, label)
	for _, x := range xs {
		fmt.Printf(" %T:%v", x, x)
	}
	fmt.Println()
}
func guard(id int, label string) {
	if r := recover(); r != nil {
		fmt.Printf("%05d %s | PANIC %v\n", id, label, r)
	}
}
`)
	for k, v := range values {
		out.WriteString(fill(helpers, k, v))
	}
	id := 0
	var calls []string
	for k, v := range values {
		for _, t := range templates {
			id++
			if skip[id] {
				continue
			}
			label := fmt.Sprintf("%q", v.typ+" "+t.name)
			body := strings.ReplaceAll(strings.ReplaceAll(fill(t.body, k, v), "@", fmt.Sprint(id)), ", L,", ", "+label+",")
			fmt.Fprintf(&out, "\nfunc u%d() {\n\tdefer guard(%d, %s)\n%s\n}\n", id, id, label, body)
			calls = append(calls, fmt.Sprintf("u%d", id))
		}
	}
	out.WriteString("\nfunc main() {\n")
	for _, c := range calls {
		out.WriteString("\t" + c + "()\n")
	}
	out.WriteString("}\n")
	fmt.Print(out.String())
	fmt.Fprintln(os.Stderr, "units:", id, "skipped:", len(skip))
}
