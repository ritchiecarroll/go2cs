package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type mid struct{ counter }

type holder struct {
	mids [2]mid
}

func ret() [2]mid { var a [2]mid; return a }

func main() {
	var grid [2][2]mid
	for _, row := range grid {
		row[0].inc()
	}
	row := grid[1]
	row[1].inc()
	fmt.Println("1", grid[0][0].n, grid[1][0].n, grid[1][1].n, row[1].n)

	hs := []holder{{}, {}}
	for _, h := range hs {
		h.mids[0].inc()
	}
	h2 := hs[1]
	h2.mids[1].inc()
	fmt.Println("2", hs[0].mids[0].n, hs[1].mids[1].n, h2.mids[1].n)

	m := map[string][2]mid{"a": {}}
	v := m["a"]
	v[0].inc()
	fmt.Println("3", m["a"][0].n, v[0].n)

	r := ret()
	r[1].inc()
	var iface any = r
	r[1].inc()
	fmt.Println("4", r[1].n, iface.([2]mid)[1].n)

	type pair struct{ a, b [2]mid }
	var p pair
	p.b = p.a
	p.b[0].inc()
	fmt.Println("5", p.a[0].n, p.b[0].n)
}
