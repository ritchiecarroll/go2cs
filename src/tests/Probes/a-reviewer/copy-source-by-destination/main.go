// gen5 writes a Go program that crosses every place a value holding an array can be read from with every
// place it can be stored to, then changes each side and prints both. Go copies in every one of them.
// usage: gen5 [skipfile] > main.go ; skipfile holds one unit id per line to leave out.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type value struct{ typ, make, mut string }

var values = []value{
	{"[3]int", "[3]int{1, 2, 3}", "%s[0] = %d"},
	{"S", "S{[3]int{1, 2, 3}, 4}", "%s.arr[0] = %d"},
	{"[2]P", "[2]P{{1, [2]int{2, 3}}, {4, [2]int{5, 6}}}", "%s[1].tag[0] = %d"},
	{"N", "N{S{[3]int{1, 2, 3}, 4}, \"n\"}", "%s.in.arr[2] = %d"},
	{"[2][2]int", "[2][2]int{{1, 2}, {3, 4}}", "%s[1][0] = %d"},
}

const helpers = `
var g{K} = {NEW}
var gd{K} {V}

type W{K} struct {
	v   {V}
	tag string
}
type H{K} struct{ v {V} }

var gw{K} W{K}
var gs{K} []{V}
var ga{K} [2]{V}
var gm{K} map[string]{V}

func (h *H{K}) get() {V}  { return h.v }
func (h H{K}) val() {V}   { return h.v }
func (h *H{K}) set(v {V}) { h.v = v }
func keep{K}(v {V}) {V}   { return v }
func give{K}() {V}        { return g{K} }
func named{K}() (r {V}) {
	r = g{K}
	return
}
func first{K}(vs ...{V}) {V}   { return vs[0] }
func getW{K}() W{K}            { return gw{K} }
func getPW{K}() *W{K}          { return &gw{K} }
func getSl{K}() []{V}          { return gs{K} }
func getArr{K}() [2]{V}        { return ga{K} }
func getM{K}() map[string]{V}  { return gm{K} }
func two{K}() ({V}, int)       { return g{K}, 1 }
`

// a source: setup statements, the expression read, the place that still holds it (or ""), what to print for it
type source struct{ name, setup, expr, path, read string }

var sources = []source{
	{"local", "x := {NEW}", "x", "x", "x"},
	{"global", "g{K} = {NEW}", "g{K}", "g{K}", "g{K}"},
	{"field", "w := W{K}{v: {NEW}}", "w.v", "w.v", "w.v"},
	{"field through pointer", "pw := &W{K}{v: {NEW}}", "pw.v", "pw.v", "pw.v"},
	{"slice element", "sl := []{V}{{NEW}}", "sl[0]", "sl[0]", "sl[0]"},
	{"array element", "ar := [2]{V}{{NEW}, {NEW}}", "ar[1]", "ar[1]", "ar[1]"},
	{"map element", "m := map[string]{V}{\"k\": {NEW}}", "m[\"k\"]", "", "m"},
	{"dereference", "x := {NEW}\np := &x", "*p", "x", "x"},
	{"field of slice element", "ws := []W{K}{{v: {NEW}}}", "ws[0].v", "ws[0].v", "ws[0].v"},
	{"field of map element", "mw := map[string]W{K}{\"k\": {v: {NEW}}}", "mw[\"k\"].v", "", "mw"},
	{"field of field", "o := struct {\nw W{K}\nn int\n}{w: W{K}{v: {NEW}}}", "o.w.v", "o.w.v", "o.w.v"},
	{"result of a global", "g{K} = {NEW}", "give{K}()", "g{K}", "g{K}"},
	{"named result of a global", "g{K} = {NEW}", "named{K}()", "g{K}", "g{K}"},
	{"pointer method result", "h := &H{K}{{NEW}}", "h.get()", "h.v", "h.v"},
	{"value method result", "h := H{K}{{NEW}}", "h.val()", "h.v", "h.v"},
	{"closure result", "x := {NEW}\nf := func() {V} { return x }", "f()", "x", "x"},
	{"channel receive", "ch := make(chan {V}, 1)\nx := {NEW}\nch <- x", "<-ch", "x", "x"},
	{"type assertion", "x := {NEW}\nvar i any = x", "i.({V})", "x", "fmt.Sprint(x, i)"},
	{"generic result", "x := {NEW}", "id(x)", "x", "x"},
	{"element of pointer to array", "pa := &[2]{V}{{NEW}, {NEW}}", "pa[0]", "pa[0]", "pa[0]"},
	{"element of slice in map", "ms := map[string][]{V}{\"k\": {{NEW}}}", "ms[\"k\"][0]", "ms[\"k\"][0]", "ms[\"k\"][0]"},
	{"field of pointer in map", "mp := map[string]*W{K}{\"k\": {v: {NEW}}}", "mp[\"k\"].v", "mp[\"k\"].v", "mp[\"k\"].v"},
	{"promoted field", "e := struct {\nW{K}\nn int\n}{W{K}: W{K}{v: {NEW}}}", "e.v", "e.v", "e.v"},
	{"field of a struct result", "gw{K} = W{K}{v: {NEW}}", "getW{K}().v", "gw{K}.v", "gw{K}.v"},
	{"field of a pointer result", "gw{K} = W{K}{v: {NEW}}", "getPW{K}().v", "gw{K}.v", "gw{K}.v"},
	{"element of a slice result", "gs{K} = []{V}{{NEW}}", "getSl{K}()[0]", "gs{K}[0]", "gs{K}[0]"},
	{"element of an array result", "ga{K} = [2]{V}{{NEW}, {NEW}}", "getArr{K}()[1]", "ga{K}[1]", "ga{K}[1]"},
	{"element of a map result", "gm{K} = map[string]{V}{\"k\": {NEW}}", "getM{K}()[\"k\"]", "", "gm{K}"},
	{"element of a sliced slice", "sl := []{V}{{NEW}, {NEW}}", "sl[1:][0]", "sl[1]", "sl[1]"},
	{"element of a sliced array", "ar := [2]{V}{{NEW}, {NEW}}", "ar[:][1]", "ar[1]", "ar[1]"},
	{"parenthesized conversion", "x := {NEW}", "({V})(x)", "x", "x"},
	{"interface element of a slice", "x := {NEW}\nis := []any{x}", "is[0].({V})", "x", "fmt.Sprint(x, is)"},
}

// a destination: statements that store {E}, the place it went (or ""), what to print for it
type dest struct{ name, store, path, read string }

var dests = []dest{
	{"define", "d := {E}", "d", "d"},
	{"typed var", "var d {V} = {E}", "d", "d"},
	{"assign", "var d {V}\nd = {E}", "d", "d"},
	{"field", "var dw W{K}\ndw.v = {E}", "dw.v", "dw.v"},
	{"field through pointer", "dw := &W{K}{}\ndw.v = {E}", "dw.v", "dw.v"},
	{"slice element", "ds := make([]{V}, 1)\nds[0] = {E}", "ds[0]", "ds[0]"},
	{"array element", "var da [2]{V}\nda[1] = {E}", "da[1]", "da[1]"},
	{"map element", "dm := map[string]{V}{}\ndm[\"d\"] = {E}", "", "dm"},
	{"through a pointer", "d := new({V})\n*d = {E}", "(*d)", "*d"},
	{"struct literal", "dw := W{K}{v: {E}}", "dw.v", "dw.v"},
	{"pointer to struct literal", "dw := &W{K}{v: {E}}", "dw.v", "dw.v"},
	{"slice literal", "ds := []{V}{{E}}", "ds[0]", "ds[0]"},
	{"array literal", "da := [1]{V}{{E}}", "da[0]", "da[0]"},
	{"map literal", "dm := map[string]{V}{\"d\": {E}}", "", "dm"},
	{"nested literal", "dn := []W{K}{{v: {E}}}", "dn[0].v", "dn[0].v"},
	{"append", "ds := append([]{V}(nil), {E})", "ds[0]", "ds[0]"},
	{"global", "gd{K} = {E}", "gd{K}", "gd{K}"},
	{"captured variable", "var d {V}\nfunc() { d = {E} }()", "d", "d"},
	{"interface", "var di any = {E}", "", "di"},
	{"channel", "dc := make(chan {V}, 1)\ndc <- {E}\nd := <-dc", "d", "d"},
	{"argument and result", "d := keep{K}({E})", "d", "d"},
	{"variadic argument", "d := first{K}({E})", "d", "d"},
	{"pair assign", "var d {V}\nvar n int\nd, n = {E}, 1\n_ = n", "d", "d"},
	{"pair define", "d, n := {E}, 1\n_ = n", "d", "d"},
	{"named result of a literal", "d := func() (r {V}) {\nr = {E}\nreturn\n}()", "d", "d"},
	{"returned from a literal", "d := func() {V} { return {E} }()", "d", "d"},
	{"element of pointer to array", "dp := &[1]{V}{}\ndp[0] = {E}", "dp[0]", "dp[0]"},
	{"range value", "var d {V}\nfor _, e := range []{V}{{E}} {\nd = e\n}", "d", "d"},
	{"setter method", "dh := &H{K}{}\ndh.set({E})", "dh.v", "dh.v"},
	{"field of slice element", "dws := make([]W{K}, 1)\ndws[0].v = {E}", "dws[0].v", "dws[0].v"},
	{"field of pointer in map", "dmp := map[string]*W{K}{\"d\": {}}\ndmp[\"d\"].v = {E}", "dmp[\"d\"].v", "dmp[\"d\"].v"},
	{"generic box", "db := Box[{V}]{{E}}", "db.v", "db.v"},
	{"generic argument", "d := id({E})", "d", "d"},
	{"interface then assert", "var di any = {E}\nd := di.({V})", "d", "fmt.Sprint(d, di)"},
	{"defer argument", "var d {V}\nfunc() {\ndefer func(v {V}) { d = v }({E})\n}()", "d", "d"},
	{"goroutine argument", "dc := make(chan {V})\ngo func(v {V}) { dc <- v }({E})\nd := <-dc", "d", "d"},
	{"switch binding", "var d {V}\nswitch t := any({E}).(type) {\ncase {V}:\nd = t\n}", "d", "d"},
	{"if initializer", "var d {V}\nif t := {E}; true {\nd = t\n}", "d", "d"},
}

func main() {
	skip := map[int]bool{}
	only := -1
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(a, "-v=") {
			fmt.Sscan(a[3:], &only)
			continue
		}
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

func id[T any](x T) T { return x }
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
		return strings.ReplaceAll(text, "{K}", fmt.Sprint(k))
	}
	for k, v := range values {
		if only >= 0 && k != only {
			continue
		}
		out.WriteString(fill(helpers, k, v))
	}
	id := 0
	var calls []string
	for k, v := range values {
		for _, s := range sources {
			for _, d := range dests {
				id++
				if skip[id] || (s.path == "" && d.path == "") || (only >= 0 && k != only) {
					continue
				}
				label := fmt.Sprintf("%q", v.typ+" from "+s.name+" to "+d.name)
				var b strings.Builder
				b.WriteString(s.setup + "\n" + strings.ReplaceAll(d.store, "{E}", s.expr) + "\n")
				if d.path != "" {
					b.WriteString(fmt.Sprintf(v.mut, d.path, 99) + "\n")
				}
				b.WriteString("a := fmt.Sprint(" + s.read + ", \" / \", " + d.read + ")\n")
				if s.path != "" {
					b.WriteString(fmt.Sprintf(v.mut, s.path, 77) + "\n")
				}
				fmt.Fprintf(&b, "show(%d, %s, a, \"//\", %s, \"/\", %s)", id, label, s.read, d.read)
				fmt.Fprintf(&out, "\nfunc u%d() {\n\tdefer guard(%d, %s)\n%s\n}\n", id, id, label, fill(b.String(), k, v))
				calls = append(calls, fmt.Sprintf("u%d", id))
			}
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
