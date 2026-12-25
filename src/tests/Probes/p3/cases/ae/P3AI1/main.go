package main

import "fmt"

type Tri [3]int
type Grid [][3]int
type holder struct {
	t  Tri
	ts []Tri
	m  map[string]Tri
}

var global = Tri{1, 1, 1}

func (h *holder) get() Tri { return h.t }
func getGlobal() Tri       { return global }
func named() (t Tri)       { t[0] = 4; return }

func main() {
	var g Grid
	arr := [3]int{1, 2, 3}
	g = append(g, Tri(arr))
	arr[0] = 100
	t := Tri{2, 2, 2}
	g = append(g, (t))
	t[0] = 100
	h := &holder{t: Tri{3, 3, 3}, ts: []Tri{{4, 4, 4}}, m: map[string]Tri{"k": {5, 5, 5}}}
	g = append(g, h.t, h.ts[0], h.m["k"], h.get())
	h.t[0] = 100
	h.ts[0][0] = 100
	g = append(g, getGlobal(), global)
	global[0] = 100
	ch := make(chan Tri, 1)
	ct := Tri{6, 6, 6}
	ch <- ct
	g = append(g, <-ch)
	var x any = Tri{7, 7, 7}
	g = append(g, x.(Tri))
	tris := []Tri{{8, 8, 8}, {9, 9, 9}}
	for i, e := range tris {
		g = append(g, e, tris[i])
		tris[i][0] = 100
	}
	pt := &tris[1]
	g = append(g, *pt)
	pt[1] = 200
	f := func() { g = append(g, t) }
	f()
	t[1] = 300
	g = append(g, named())
	fmt.Println(g)
	for i := range g {
		g[i][2] = -1
	}
	fmt.Println(arr, t, h.t, h.ts, h.m, global, ct, x, tris)
}
