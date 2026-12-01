package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type mid struct {
	counter
	slots [3]counter
}

type holder struct {
	mids [2]mid
	sl   []mid
	one  mid
}

func main() {
	s := make([]holder, 2)
	a := &s[1]
	a.one.n = 1
	b := &s[1].mids
	b[0].n = 2
	c := &s[1].mids[1]
	c.n = 3
	d := &s[1].mids[1].n
	*d += 10
	e := &s[1].mids[1].slots[2]
	e.n = 4
	f := &s[1].one.slots[1]
	f.n = 5
	g := &s[1].one
	g.n += 6
	fmt.Println(s[1].one.n, s[1].mids[0].n, s[1].mids[1].n, s[1].mids[1].slots[2].n, s[1].one.slots[1].n)

	var h holder
	h.sl = make([]mid, 2)
	i := &h.sl[1].slots[2]
	i.n = 7
	h.sl[1].slots[2].inc()
	fmt.Println(h.sl[1].slots[2].n)

	var arr [2]holder
	arr[1].sl = make([]mid, 2)
	j := &arr[1].sl[0].slots[1]
	j.n = 8
	fmt.Println(arr[1].sl[0].slots[1].n)

	grid := make([][2]mid, 2)
	k := &grid[1][0]
	k.n = 9
	grid[1][0].inc()
	l := &grid[1][1].slots[0]
	l.n = 1
	fmt.Println(grid[1][0].n, grid[1][1].slots[0].n)
}
