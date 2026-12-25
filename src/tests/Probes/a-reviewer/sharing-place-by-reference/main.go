// gen6 writes a Go program about sharing: every addressable place that holds a value with an array inside,
// crossed with every way of taking a reference to it (a pointer, a pointer to a part, a slice over the inner
// array, a closure). It writes through the reference, prints both, writes to the place, prints both.
// usage: gen6 [skipfile] > main.go ; skipfile holds one unit id per line to leave out.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// a value type: how to make one, the path to its inner array, the index used there, the path to that int
type value struct {
	typ, make, inner string
	idx              int
	sub              string
}

var values = []value{
	{"[3]int", "[3]int{1, 2, 3}", "", 0, "[0]"},
	{"S", "S{[3]int{1, 2, 3}, 4}", ".arr", 0, ".arr[0]"},
	{"[2]P", "[2]P{{1, [2]int{2, 3}}, {4, [2]int{5, 6}}}", "[1].tag", 0, "[1].tag[0]"},
	{"N", "N{S{[3]int{1, 2, 3}, 4}, \"n\"}", ".in.arr", 2, ".in.arr[2]"},
	{"[2][2]int", "[2][2]int{{1, 2}, {3, 4}}", "[1]", 0, "[1][0]"},
}

const helpers = `
var g{K} = {NEW}

type W{K} struct {
	v   {V}
	tag string
}

var gw{K} W{K}
var gs{K} []{V}

func getPW{K}() *W{K} { return &gw{K} }
func getSl{K}() []{V} { return gs{K} }
func ref{K}(p *{V}) *{V} {
	(*p){SUB} = 99
	return p
}
`

type place struct{ name, open, setup, place, read, close string }

var places = []place{
	{"local", "", "x := {NEW}", "x", "x", ""},
	{"global", "", "g{K} = {NEW}", "g{K}", "g{K}", ""},
	{"field", "", "w := W{K}{v: {NEW}}", "w.v", "w.v", ""},
	{"field through pointer", "", "pw := &W{K}{v: {NEW}}", "pw.v", "pw.v", ""},
	{"slice element", "", "sl := []{V}{{NEW}}", "sl[0]", "sl[0]", ""},
	{"array element", "", "ar := [2]{V}{{NEW}, {NEW}}", "ar[1]", "ar[1]", ""},
	{"dereference", "", "x := {NEW}\np := &x", "(*p)", "x", ""},
	{"field of slice element", "", "ws := []W{K}{{v: {NEW}}}", "ws[0].v", "ws[0].v", ""},
	{"field of field", "", "o := struct {\nw W{K}\nn int\n}{w: W{K}{v: {NEW}}}", "o.w.v", "o.w.v", ""},
	{"element of pointer to array", "", "pa := &[2]{V}{{NEW}, {NEW}}", "pa[0]", "pa[0]", ""},
	{"element of slice in map", "", "ms := map[string][]{V}{\"k\": {{NEW}}}", "ms[\"k\"][0]", "ms[\"k\"][0]", ""},
	{"field of pointer in map", "", "mp := map[string]*W{K}{\"k\": {v: {NEW}}}", "mp[\"k\"].v", "mp[\"k\"].v", ""},
	{"promoted field", "", "e := struct {\nW{K}\nn int\n}{W{K}: W{K}{v: {NEW}}}", "e.v", "e.v", ""},
	{"field of a pointer result", "", "gw{K} = W{K}{v: {NEW}}", "getPW{K}().v", "gw{K}.v", ""},
	{"element of a slice result", "", "gs{K} = []{V}{{NEW}}", "getSl{K}()[0]", "gs{K}[0]", ""},
	{"element of a sliced slice", "", "sl := []{V}{{NEW}, {NEW}}", "sl[1:][0]", "sl[1]", ""},
	{"element of a sliced array", "", "ar := [2]{V}{{NEW}, {NEW}}", "ar[:][1]", "ar[1]", ""},
	{"parameter", "func(x {V}) {", "", "x", "x", "}({NEW})"},
	{"named result", "_ = func() (x {V}) {\nx = {NEW}", "", "x", "x", "return\n}()"},
	{"local used from a closure", "x := {NEW}\nfunc() {", "", "x", "x", "}()"},
	{"range variable", "for _, x := range []{V}{{NEW}} {", "", "x", "x", "}"},
	{"field of pointer in an interface", "", "var ia any = &W{K}{v: {NEW}}", "ia.(*W{K}).v", "ia.(*W{K}).v", ""},
	{"field of pointer in a slice", "", "sp := []*W{K}{{v: {NEW}}}", "sp[0].v", "sp[0].v", ""},
	{"local read by another closure", "", "x := {NEW}\nrdx := func() {V} { return x }\n_ = rdx", "x", "x", ""},
	{"local whose address is kept", "", "x := {NEW}\npx := &x\n_ = px", "x", "x", ""},
	{"new", "", "nx := new({V})\n*nx = {NEW}", "(*nx)", "*nx", ""},
}

type ref struct{ name, store, write, read string }

var refs = []ref{
	{"pointer", "r := &{P}", "(*r){SUB} = 99", "*r, r == &{P}"},
	{"pointer to a part", "r := &{P}{SUB}", "*r = 99", "*r, r == &{P}{SUB}"},
	{"slice of the inner array", "r := {P}{I}[:]", "r[{N}] = 99", "r, len(r), cap(r)"},
	{"slice from the index", "r := {P}{I}[{N}:]", "r[0] = 99", "r"},
	{"short slice then append", "r := {P}{I}[:{N}]", "r = append(r, 99)", "r, r[:cap(r)]"},
	{"capped slice then append", "r := {P}{I}[:{N}:{N}]", "r = append(r, 99)", "r"},
	{"copy into a slice of it", "r := {P}{I}[:]", "copy(r[{N}:], []int{99})", "r"},
	{"pointer from a function", "r := ref{K}(&{P})", "", "*r"},
	{"closures", "wr := func(v int) { {P}{SUB} = v }\nrd := func() {V} { return {P} }", "wr(99)", "rd()"},
	{"pointer in a slice", "hold := []*{V}{&{P}}", "(*hold[0]){SUB} = 99", "*hold[0]"},
	{"pointer in a struct", "hp := struct{ p *{V} }{&{P}}\nhp2 := hp", "(*hp2.p){SUB} = 99", "*hp.p"},
	{"pointer in an interface", "var ia2 any = &{P}\nr := ia2.(*{V})", "(*r){SUB} = 99", "*r"},
	{"pointer through a channel", "cp := make(chan *{V}, 1)\ncp <- &{P}\nr := <-cp", "(*r){SUB} = 99", "*r"},
	{"pointer in a map", "mpp := map[string]*{V}{\"r\": &{P}}", "(*mpp[\"r\"]){SUB} = 99", "*mpp[\"r\"]"},
	{"pointer to pointer", "r := &{P}\nrr := &r", "(**rr){SUB} = 99", "**rr"},
	{"pointer copied", "r := &{P}\nr2 := r", "(*r2){SUB} = 99", "*r, r == r2"},
	{"selector through the pointer", "r := &{P}", "r{SUB} = 99", "*r"},
	{"pointer to the inner array", "r := &{P}{I}", "r[{N}] = 99", "*r, len(r)"},
	{"range over the pointer", "r := &{P}{I}", "for i := range r {\nr[i] += 10\n}", "*r"},
	{"slice passed to a function", "r := {P}{I}[:]", "setAt(r, {N}, 99)", "r"},
	{"pointer through a generic", "r := idp(&{P})", "(*r){SUB} = 99", "*r"},
	{"deferred write", "r := &{P}", "func() {\ndefer func() { (*r){SUB} = 99 }()\n}()", "*r"},
	{"goroutine write", "r := &{P}\ndone := make(chan bool)", "go func() {\n(*r){SUB} = 99\ndone <- true\n}()\n<-done", "*r"},
	{"slice in a slice", "r := [][]int{{P}{I}[:]}", "r[0][{N}] = 99", "r[0]"},
	{"slice in a copied struct", "hs := struct{ s []int }{{P}{I}[:]}\nhs2 := hs", "hs2.s[{N}] = 99", "hs.s"},
	{"resliced to capacity", "r := {P}{I}[:1]\nr = r[:cap(r)]", "r[{N}] = 99", "r"},
	{"range over the slice by index", "r := {P}{I}[:]", "for i := range r {\nr[i] *= 2\n}", "r"},
	{"range value does not write", "r := {P}{I}[:]", "for _, e := range r {\ne = 99\n_ = e\n}", "r"},
	{"increment through the pointer", "r := &{P}{SUB}", "*r += 5\n(*r)++", "*r"},
	{"swap through pointers", "r := &{P}{SUB}\nother := 99", "*r, other = other, *r", "*r, other"},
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

func idp[T any](p *T) *T        { return p }
func setAt(s []int, i, v int)   { s[i] = v }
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
	fill := func(text string, k int, v value, p string) string {
		text = strings.ReplaceAll(text, "{P}", p)
		text = strings.ReplaceAll(text, "{V}", v.typ)
		text = strings.ReplaceAll(text, "{NEW}", v.make)
		text = strings.ReplaceAll(text, "{I}", v.inner)
		text = strings.ReplaceAll(text, "{SUB}", v.sub)
		text = strings.ReplaceAll(text, "{N}", fmt.Sprint(v.idx))
		return strings.ReplaceAll(text, "{K}", fmt.Sprint(k))
	}
	for k, v := range values {
		out.WriteString(fill(helpers, k, v, ""))
	}
	id := 0
	var calls []string
	for k, v := range values {
		for _, p := range places {
			for _, r := range refs {
				id++
				if skip[id] {
					continue
				}
				label := fmt.Sprintf("%q", v.typ+" "+p.name+" by "+r.name)
				var b strings.Builder
				for _, part := range []string{p.open, p.setup, r.store, r.write} {
					if part != "" {
						b.WriteString(part + "\n")
					}
				}
				b.WriteString("a := fmt.Sprint(" + p.read + ", \" / \", " + r.read + ")\n")
				b.WriteString("{P}{SUB} = 77\n")
				fmt.Fprintf(&b, "show(%d, %s, a, \"//\", %s, \"/\", %s)\n%s", id, label, p.read, r.read, p.close)
				fmt.Fprintf(&out, "\nfunc u%d() {\n\tdefer guard(%d, %s)\n%s\n}\n", id, id, label, fill(b.String(), k, v, fill(p.place, k, v, "")))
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
