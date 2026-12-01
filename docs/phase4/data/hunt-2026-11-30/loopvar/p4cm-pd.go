package main

import "fmt"

type Mu struct{ held int }

func (l *Mu) Lock()   { l.held++ }
func (l *Mu) Unlock() { l.held-- }

type cache struct {
	Mu
	m map[string]int
}

type app struct{ c cache }

// v7: a pointer method promoted through the field's own embed, called in a closure.
func v7() {
	a := app{c: cache{m: map[string]int{}}}
	set := func(k string) {
		a.c.Lock()
		a.c.m[k]++
	}
	set("x")
	fmt.Println("v7", a.c.held, a.c.m["x"])
}

// v8: the same receiver written explicitly.
func v8() {
	a := app{c: cache{m: map[string]int{}}}
	set := func() { a.c.Mu.Lock() }
	set()
	fmt.Println("v8", a.c.held)
}

// v9: an array element receiver in a closure (the struct copy shares the array's storage today).
func v9() {
	var locks [2]Mu
	take := func(i int) { locks[i].Lock() }
	take(1)
	fmt.Println("v9", locks[1].held)
}

func main() {
	v7()
	v8()
	v9()
}
