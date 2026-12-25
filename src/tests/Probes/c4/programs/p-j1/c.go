package main

import "fmt"

var C = trace("C", 3)
var F = func() int { return trace("F", G) }()
var G = trace("G", 5)

func trace(s string, v int) int { log = append(log, s); return v }
func init()                     { log = append(log, "c.init"); reg["c"] = len(reg) }

type rec struct {
	name string
	sub  *rec
	fn   func(*rec) string
}

var root = &rec{name: "root", fn: show, sub: &rec{name: "kid"}}

func show(r *rec) string {
	if r == nil {
		return "."
	}
	return r.name + "/" + show(r.sub)
}

type Temp float64
type Conv struct{ From, To func(Temp) Temp }

var convs = map[string]Conv{"f": {func(t Temp) Temp { return (t - 32) * 5 / 9 }, func(t Temp) Temp { return t*9/5 + 32 }}}

func main() {
	fmt.Println(log)
	fmt.Println(A, B, C, D, E, F, G, scale, reg, len(hooks))
	for _, h := range hooks {
		h()
	}
	fmt.Println(root.fn(root), tab[0].f(4), tab[1].f(4), tab[0].n)
	vs := []any{locA(), locB(), locC(), locGen(1), locGen("s"), item{1}}
	for i, v := range vs {
		_, top := v.(item)
		fmt.Printf("%v %T %t |", v, v, top)
		for j := range i {
			if v == vs[j] {
				fmt.Print(" EQ", i, j)
			}
		}
	}
	fmt.Println(locA() == locA(), locGen(1) == locGen(1), locGen(1) == locGen(int8(1)))
	fmt.Printf("%.1f %.1f %T\n", convs["f"].From(212), convs["f"].To(100), convs["f"].From(1))
}
