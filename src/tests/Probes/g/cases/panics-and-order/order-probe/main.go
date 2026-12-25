// Which operands gc reads AFTER a later call in the same expression ("after") vs before ("before").
package main

import "fmt"

var g = 1
var sl = []int{1}
var m = map[string]int{"k": 1}
var str = "a"

type T struct{ x int }

func setG() int        { g = 2; return 0 }
func setSl() int       { sl[0] = 2; return 0 }
func growSl() int      { sl = append(sl, 9, 9); return 0 }
func setM() int        { m["k"] = 2; return 0 }
func setStr() int      { str = "bb"; return 0 }
func setP(p *int) int  { *p = 2; return 0 }
func setT(t *T) int    { t.x = 2; return 0 }

func show(name string, v any, _ int) { fmt.Printf("%-22s %v\n", name, v) }

func ret() (int, int) { g = 1; return g, setG() }

func main() {
	g = 1
	show("package-var", g, setG())
	sl = []int{1}
	show("slice-index", sl[0], setSl())
	sl = []int{1}
	show("len-builtin", len(sl), growSl())
	m = map[string]int{"k": 1}
	show("map-index", m["k"], setM())
	str = "a"
	show("string-var", str, setStr())
	x := 1
	p := &x
	show("deref", *p, setP(p))
	t := &T{x: 1}
	show("ptr-field", t.x, setT(t))
	c := 1
	f := func() int { c = 2; return 0 }
	show("captured-local", c, f())
	arr := [1]int{1}
	show("array-index-local", arr[0], setP(&arr[0]))

	// Contexts other than an argument list.
	g = 1
	lit := []int{g, setG()}
	fmt.Printf("%-22s %v\n", "composite-literal", lit[0])
	g = 1
	a, b := g, setG()
	fmt.Printf("%-22s %v\n", "multi-assign-rhs", a+0*b)
	r, _ := ret()
	fmt.Printf("%-22s %v\n", "return-list", r)
	g = 1
	fmt.Printf("%-22s %v\n", "binary-left-global", g+setG())
	g = 1
	sum := g*10 + setG()
	fmt.Printf("%-22s %v\n", "nested-binary", sum)
}
