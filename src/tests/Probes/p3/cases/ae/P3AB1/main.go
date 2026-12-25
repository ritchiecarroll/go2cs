package main

import "fmt"

type Tri [3]int
type Grid [][3]int
type holder struct{ t Tri }

func mk() Tri { return Tri{7, 8, 9} }

func main() {
	var g Grid
	t := Tri{1, 2, 3}
	g = append(g, t)
	t[0] = 100
	fmt.Println(g[0], t)
	h := holder{Tri{4, 5, 6}}
	g = append(g, h.t)
	h.t[1] = 200
	fmt.Println(g[1], h.t)
	ts := []Tri{{10, 11, 12}}
	g = append(g, ts[0])
	ts[0][2] = 300
	fmt.Println(g[2], ts[0])
	pt := &Tri{13, 14, 15}
	g = append(g, *pt)
	pt[0] = 400
	fmt.Println(g[3], *pt)
	g = append(g, mk(), t)
	m := map[string]Tri{"k": {16, 17, 18}}
	g = append(g, m["k"])
	fmt.Println(g, len(g))
	g[0][0] = -1
	g[5][1] = -2
	fmt.Println(t, g[0], g[5])
	var z Tri
	g = append(g, z)
	z[2] = 5
	fmt.Println(g[7], z)
	fmt.Printf("%T %T\n", g, g[0])
}
