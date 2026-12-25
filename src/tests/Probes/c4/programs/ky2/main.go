package main

import "fmt"

const (
	c    = 5
	s    = 2
	r    = 'r'
	b30  = 30
	tC int = 5
)

type H struct{ A any }

func t(x any) string { return fmt.Sprintf("%T=%v", x, x) }
func two() (any, any) { return c << 2, 1 << s }
func key(m map[any]int) string {
	for k := range m {
		return t(k)
	}
	return "none"
}

func main() {
	var x any = c << 2
	x2 := any(c << s)
	n := map[string]map[any]int{"a": {}, "b": {}, "c": {}, "d": {}, "e": {}, "f": {}, "g": {}}
	n["a"][c<<2] = 1
	n["b"][1<<s] = 1
	n["c"][c<<2+1] = 1
	n["d"][r<<1] = 1
	n["e"][c>>1] = 1
	n["f"][tC<<2] = 1
	n["g"][(c<<2)] = 1
	o := map[any]int{}
	o[c<<2] = 1
	fmt.Println(t(x), t(x2), t(c<<2), t(c>>1), t(1<<s), t(c<<2|1), t(r<<1))
	for _, k := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		fmt.Print(k, " ", key(n[k]), "; ")
	}
	fmt.Println(key(o))
	p, q := two()
	h := H{c << 2}
	h.A = c >> 1
	m := map[string]any{"k": c << s}
	m["j"] = c << 2
	l := []any{c << 2, 1 << b30, c&3 | 8, c &^ 1, c ^ 2, c % 3, c / 2}
	fmt.Println(t(p), t(q), t(h.A), t(m["k"]), t(m["j"]), len(l))
	for _, e := range l {
		fmt.Print(t(e), " ")
	}
	mm := map[string]map[string]any{"a": {}}
	mm["a"]["b"] = c << 2
	ch := make(chan any, 1)
	ch <- c << 2
	fmt.Println(t(mm["a"]["b"]), t(<-ch))
	_, ok := n["a"][c<<2]
	fmt.Println(ok, n["a"][20])
	delete(n["a"], c<<2)
	fmt.Println(len(n["a"]))
}
