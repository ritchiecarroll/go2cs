package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

var kept *counter

func (c *counter) keep() { kept = c; c.n += 10 }

type mid struct {
	counter
	slots [3]counter
}

type holder struct {
	mids [2]mid
}

func (h holder) valRecvKeep() int { h.mids[1].keep(); kept.n++; return h.mids[1].n }

func paramKeep(arr [2]mid) int { arr[0].keep(); kept.n++; return arr[0].n }

func main() {
	var h holder
	fmt.Println("1", h.valRecvKeep(), paramKeep(h.mids), h.mids[0].n, h.mids[1].n)

	s := make([]holder, 2)
	p := &s[1].mids[1]
	p.n = 5
	q := &s[1].mids[1].slots[2]
	q.n = 6
	s[1].mids[1].slots[2].inc()
	s[1].mids[1].counter.inc()
	s[1].mids[1].inc()
	fmt.Println("2", s[1].mids[1].n, s[1].mids[1].slots[2].n)

	m := map[string]*holder{"a": {}}
	m["a"].mids[1].inc()
	fmt.Println("3", m["a"].mids[1].n)

	ps := &holder{}
	ps.mids[1].inc()
	fmt.Println("4", ps.mids[1].n)

	var nested struct {
		hs [2]holder
	}
	nested.hs[1].mids[0].inc()
	fmt.Println("5", nested.hs[1].mids[0].n)
}
