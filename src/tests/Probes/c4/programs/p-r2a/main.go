package main

import (
	"fmt"
	"net"
	"sort"
)

type pair [2]int
type grid [][2]int
type words []string
type fixed [4]string
type garr [4][2]int
type gen[T any] [][2]T
type gen1[T any] []T
type rec []rec
type fns []func() int
type holder struct{ at [2]int }
type hs []holder
type anys []any
type inner struct {
	g grid
	a [][2]int
}
type day int

const (
	zero = iota
	one
	two
	three
)
const dtwo day = 2

var pkg = [][2]int{2: {1, 2}}
var pkgg = grid{two: {1, 2}}

func tgen[T any](v T) []T   { return []T{two: v} }
func tgen2[T any](v T) []T  { return []T{2: v} }
func arrs[T any](v T) [][2]T { return [][2]T{2: {v, v}} }

func show(name string, g [][2]int) {
	fmt.Print(name, " ", len(g), cap(g), " ")
	for i := range g {
		fmt.Print(len(g[i]), g[i] == [2]int{}, " ")
		g[i][1]++
	}
	fmt.Println(g)
}

func main() {
	a := [2]int{7, 8}
	show("pkg", pkg)
	show("pkgg", pkgg)
	show("lit", [][2]int{2: {1, 2}})
	show("const", [][2]int{two: {1, 2}})
	show("rev", [][2]int{3: {1, 2}, 1: a})
	show("revc", [][2]int{three: {1, 2}, one: a})
	show("full", [][2]int{1: {1, 2}, 0: a})
	show("fullc", [][2]int{one: {1, 2}, zero: a})
	show("mixed", [][2]int{{1, 1}, 3: a, {4, 4}})
	show("mixedc", [][2]int{{1, 1}, three: a, {4, 4}})
	show("rune", [][2]int{'\x02': a})
	show("expr", [][2]int{one + 1: a, len("abc") + 1: a})
	show("typed", [][2]int{dtwo: a})
	show("grid", grid{2: a})
	show("gridc", grid{two: a, 0: {5}})
	show("gridfull", grid{0: a, 1: a})
	show("gridfullc", grid{one: a, zero: a})
	show("elide", map[string][][2]int{"k": {2: a}}["k"])
	show("elidec", map[string]grid{"k": {two: a}}["k"])
	show("elideg", []grid{{2: a}}[0])
	show("ptr", *&[][2]int{2: a})
	show("ptrg", *&grid{two: a})
	show("elideptr", *[]*grid{{two: a}}[0])
	show("elideptr2", *[]*[][2]int{{2: a}}[0])
	show("fld", inner{g: grid{two: a}, a: [][2]int{two: a}}.a)
	show("fldg", inner{g: grid{two: a}, a: [][2]int{two: a}}.g)
	show("append", append([][2]int{1: a}, [2]int{}))
	show("gen", gen[int]{2: a})
	show("genc", gen[int]{two: a})
	show("conv", grid([][2]int{two: a}))
	a[0] = 100
	fmt.Println(pkgg, a)
	fmt.Println(words{two: "x"}, len(words{two: "x"}), words{2: "x", 0: "y"}, fixed{two: "z"}, fixed{2: "z"}, garr{two: {1}}, garr{2: a}, garr{1: a, {5, 6}})
	fmt.Println(gen1[string]{two: "q"}, gen1[[2]int]{two: a}[2], len(rec{two: {}}), rec{2: rec{}}[0] == nil, len(rec{two: {one: nil}}[2]))
	f := fns{two: func() int { return 4 }}
	fmt.Println(f[0] == nil, f[2](), anys{two: 5}, anys{2: a}, []any{two: a})
	h := hs{two: {a}}
	h[0].at[1] = 3
	h1 := []holder{2: {a}}
	h1[1].at[1] = 3
	h2 := []holder{two: {a}}
	h2[1].at[1] = 3
	fmt.Println(h, h1, h2)
	s := []struct{ a, b [2]string }{two: {}}
	s[0].a[1] = "x"
	fmt.Printf("%q\n", s)
	d := [][2][3]int{two: {{1}}}
	d[0][1][2] = 5
	d2 := [][2][3]int{1: {1: {1}}}
	d2[0][1][2] = 5
	dd := [][][2]int{one: {one: {1, 2}}, {1: {3, 4}}}
	dd[1][0][1] = 9
	dd[2][0][1] = 9
	fmt.Println(d, d2, dd)
	p := []pair{2: {1, 2}}
	p[0][1] = 2
	pc := []pair{two: {1, 2}}
	pc[0][1] = 2
	fmt.Println(p, pc, [][2]*int{one: {}}, [][0]int{two: {}}, [][2]pair{one: {}})
	fmt.Println(sort.IntSlice{3: 5}, sort.IntSlice{three: 5}, sort.StringSlice{one: "b"}, net.IP{3: 1}, net.IP{three: 1})
	fmt.Println(tgen(3), tgen2("x"), arrs(2), arrs("s"), len(tgen(a)), tgen(a)[2])
	arr := [...][2]int{two: a}
	arr[0][1] = 3
	arr3 := [5][2]int{two: a}
	arr3[4][1] = 3
	fmt.Println(arr, arr3)
	b1, b2 := grid{two: a}, grid{2: a}
	a[1] = -1
	b1[0][0] = 1
	fmt.Println(b1, b2, b1[1])
	sl := grid{two: a}[1:]
	sl[0][0] = 6
	fmt.Println(sl, len(sl), cap(sl))
	for i, v := range (grid{two: a}) {
		v[0]++
		fmt.Print(i, v)
	}
	fmt.Println([][2]string{two: {"a"}}[1][1] == "", len([]byte{two: 1}), string([]byte{two: 'x', 0: 'y', one: 'z'}), []error{one: nil}, []map[string]int{two: {"a": 1}}, [][]int{two: {1}})
}
