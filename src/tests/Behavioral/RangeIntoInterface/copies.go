package main

import "fmt"

type grid [2]int
type board struct{ cells grid }
type table struct {
	name string
	top  board
}

func (g grid) M() int  { return g[0]*10 + g[1] }
func (b board) M() int { return b.cells.M() }
func (t table) M() int { return t.top.M() }

// The variable holds a copy of the element, so what is written to the slice, array or map later is not seen in it.
func copies() {
	grids := []grid{{1, 2}, {3, 4}}
	_, g := ofSlice(grids)
	h, a, e, n := ofCore(grids), ofAny(grids), ofCoreAny(grids), ofElement(grids)[1]

	boards := []board{{grid{1, 2}}}
	tables := []table{{"t", board{grid{5, 6}}}}
	unnamed := [][2]int{{7, 8}}
	nested := [1][2]grid{{{1, 2}, {3, 4}}}
	byGrid := map[grid]board{{1, 2}: {grid{3, 4}}}
	pointed := &[1]grid{{1, 2}}

	var x, y, z, u, w, p, mk, mv any
	var m measured
	for _, x = range grids {
	}
	for _, m = range grids {
	}
	for _, y = range boards {
	}
	for _, z = range tables {
	}
	for _, u = range unnamed {
	}
	for _, w = range nested {
	}
	for _, p = range pointed {
	}
	for mk, mv = range byGrid {
	}

	// The target is a field, an element of a slice or of a map, or behind a pointer.
	var held struct {
		x any
		m measured
	}
	slots, named, q := make([]any, 1), map[string]measured{}, new(any)
	for _, held.x = range grids {
	}
	for _, held.m = range tables {
	}
	for _, slots[0] = range boards {
	}
	for _, named["k"] = range grids {
	}
	for _, *q = range grids {
	}

	// The loop's own body can write the element too.
	inside := 0
	for i, x := 0, any(nil); i < 1; i++ {
		for i, x = range grids {
			grids[i][0] += 50
			inside += x.(grid)[0]
		}
	}

	grids[1][1], boards[0].cells[0], tables[0].top.cells[1] = 80, 90, 70
	unnamed[0][0], nested[0][1][0], pointed[0][1] = 90, 90, 90
	fmt.Println("generic", g.M(), h.M(), a, e, n.M())
	fmt.Println("plain", x, m.M(), y, z, u, w, p, mk, mv)
	fmt.Println("targets", held.x, held.m.M(), slots, named["k"].M(), *q)
	fmt.Println("inside", inside, grids)

	// Two elements in one interface slice are two values.
	all := make([]any, 2)
	i := 0
	for i, all[i] = range grids {
	}
	grids[0][0] = 0
	fmt.Println("elements", all)
}
