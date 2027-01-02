// A comma-ok map read (`v, ok := m[k]`) hands out a copy of the map's value, as every read of a map in Go does. A value that
// is an array, or a struct that holds one, came out sharing the map's own storage, so `if v, ok := m[k]; ok { v[0] = 9 }`
// changed the map without a word. Each case writes to what it read and prints both.
package main

import (
	"fmt"
	"maps"
	"reflect"
	"sort"
	"sync"
)

type row [2]int

type table map[string][2]int

type holder struct {
	name  string
	cells [2]int
	next  *holder
}

type deep struct {
	h    holder
	grid [2][2]int
}

type cache[K comparable, V any] struct{ items map[K]V }

func (c *cache[K, V]) get(k K) (V, bool) { v, ok := c.items[k]; return v, ok }

func lookup(m map[string][2]int, k string) (v [2]int, ok bool) {
	v, ok = m[k]
	return
}

func find[V any](m map[string]V, k string) (v V, ok bool) {
	v, ok = m[k]
	return
}

func core[M ~map[string]V, V any](m M, k string) V {
	v, ok := m[k]
	if !ok {
		panic("missing")
	}
	return v
}

func bump(a *[2]int) { a[0] += 100 }

var global = map[string][2]int{"g": {1, 2}}
var fromGlobal, globalOk = global["g"]

func fresh() map[string][2]int { return map[string][2]int{"a": {1, 2}, "b": {3, 4}} }

func forms() {
	m := fresh()
	v, ok := m["a"]
	v[0] = 9
	fmt.Println("define:", m, v, ok)

	var w, found = m["a"]
	w[1] = 8
	fmt.Println("var:", m, w, found)

	if x, ok := m["b"]; ok {
		x[0] = 7
		fmt.Println("if:", m, x)
	}

	switch x, ok := m["b"]; {
	case ok:
		x[1] = 6
		fmt.Println("switch:", m, x)
	}

	for x, ok := m["a"]; ok; x, ok = m["none"] {
		x[0]++
		fmt.Println("for:", m, x)
	}

	var y [2]int
	view := y[:]
	y, ok = m["a"]
	y[0] = 5
	fmt.Println("assign:", m, y, view, ok)

	s := make([][2]int, 2)
	s[1], ok = m["b"]
	s[1][0] = 4
	fmt.Println("element:", m, s, ok)

	var h holder
	h.cells, ok = m["b"]
	h.cells[1] = 3
	fmt.Println("field:", m, h.cells, ok)

	p, _ := m["a"]
	bump(&p)
	fmt.Println("pointer:", m, p)

	z, _ := m["a"]
	add := func() { z[1] += 50 }
	add()
	fmt.Println("closure:", m, z)

	old, ok := m["a"]
	m["a"] = [2]int{70, 71}
	fmt.Println("kept:", m, old, ok)

	k, ok := m["b"]
	n := map[string][2]int{"copy": k}
	k[0] = 60
	fmt.Println("stored:", m, n, k, ok)

	_, ok = m["b"]
	fmt.Println("presence:", ok)

	fromGlobal[0] = 11
	fmt.Println("package:", global, fromGlobal, globalOk)
}

// chain walks a map from key to key. The second read stored its value over the first entry.
func chain() {
	next := map[string]string{"a": "b", "b": "c"}
	m := map[string][2]int{"a": {1, 2}, "b": {3, 4}, "c": {5, 6}}
	sum := 0
	k := "a"
	for v, ok := m[k]; ok; v, ok = m[k] {
		v[0] *= 10
		sum += v[0] + v[1]
		k = next[k]
	}
	fmt.Println("chain:", m, sum)

	hs := map[string]holder{"a": {cells: [2]int{1, 2}}, "b": {cells: [2]int{3, 4}}}
	k = "a"
	for h, ok := hs[k]; ok; h, ok = hs[k] {
		h.cells[1] = 0
		k = next[k]
	}
	fmt.Println("chain of structs:", hs["a"].cells, hs["b"].cells)
}

// literals reads inside function literals, deferred and spawned ones included.
func literals() {
	m := fresh()
	read := func(k string) ([2]int, bool) {
		v, ok := m[k]
		v[0]++
		return v, ok
	}
	a, _ := read("a")
	b, ok := read("a")
	fmt.Println("literal:", m, a, b, ok)

	done := make(chan [2]int)
	go func() {
		v, ok := m["b"]
		if ok {
			v[1] = 40
		}
		done <- v
	}()
	fmt.Println("goroutine:", <-done, m)

	func() {
		defer func() {
			if v, ok := m["b"]; ok {
				v[0] = 30
			}
		}()
	}()
	fmt.Println("deferred:", m)

	var each func(ks ...string) int
	each = func(ks ...string) int {
		if len(ks) == 0 {
			return 0
		}
		v, _ := m[ks[0]]
		v[0] += 1000
		return v[0] + each(ks[1:]...)
	}
	fmt.Println("recursive:", each("a", "b", "a"), m)
}

// received and asserted are the other two comma-ok forms: a send copies what it is given, and an assertion copies what
// the interface holds.
func received() {
	c := make(chan [2]int, 4)
	x := [2]int{1, 2}
	c <- x
	c <- x
	x[0] = 7
	a, ok := <-c
	a[1] = 8
	b, _ := <-c
	fmt.Println("receive:", x, a, b, ok)

	c <- b
	c <- b
	if v, ok := <-c; ok {
		v[0] = 9
	}
	b, ok = <-c
	fmt.Println("receive into a variable:", b, ok)

	m := fresh()
	c <- m["a"]
	d, _ := <-c
	d[0] = 6
	close(c)
	e, ok := <-c
	e[1] = 5
	g, _ := <-c
	fmt.Println("receive from a map, then closed:", m, d, e, g, ok)

	hc := make(chan holder, 2)
	h := holder{cells: [2]int{1, 2}}
	hc <- h
	hc <- h
	h1, _ := <-hc
	h1.cells[0] = 4
	h2, _ := <-hc
	fmt.Println("receive a struct:", h.cells, h1.cells, h2.cells)
}

func asserted() {
	var i any = [2]int{1, 2}
	a, ok := i.([2]int)
	a[0] = 9
	var b, _ = i.([2]int)
	b[1] = 8
	fmt.Println("assert:", i, a, b, ok)

	if v, ok := i.([2]int); ok {
		v[0] = 7
	}
	for v, ok := i.([2]int); ok; v, ok = any(nil).([2]int) {
		v[0] = 6
	}
	var c [2]int
	c, ok = i.([2]int)
	c[0] = 5
	fmt.Println("assert in if, for and assign:", i, c, ok)

	i = holder{cells: [2]int{1, 2}}
	h, _ := i.(holder)
	h.cells[0] = 4
	again, _ := i.(holder)
	fmt.Println("assert a struct:", again.cells, h.cells)

	m := map[string]any{"k": [2]int{1, 2}}
	d, _ := m["k"].([2]int)
	d[0] = 3
	switch v := m["k"].(type) {
	case [2]int:
		v[1] = 2000
	}
	fmt.Println("assert out of a map:", m, d)
}

func values() {
	r := map[int]row{1: {1, 2}}
	a, ok := r[1]
	a[0] = 9
	fmt.Println("named array:", r, a, ok)

	t := table{"a": {1, 2}}
	b, ok := t["a"]
	b[0] = 9
	fmt.Println("named map:", t, b, ok)

	g := map[int][2][2]int{1: {{1, 2}, {3, 4}}}
	c, ok := g[1]
	c[1][0] = 9
	inner := c[0]
	inner[0] = 8
	fmt.Println("nested array:", g, c, inner, ok)

	tail := &holder{name: "tail"}
	hs := map[int]holder{1: {"h", [2]int{1, 2}, tail}}
	d, ok := hs[1]
	d.cells[0] = 9
	d.name = "changed"
	d.next.name = "shared"
	fmt.Println("struct:", hs[1].cells, hs[1].name, hs[1].next.name, d.cells, d.name, d.next == tail, ok)

	ds := map[int]deep{1: {holder{cells: [2]int{1, 2}}, [2][2]int{{1, 2}, {3, 4}}}}
	if e, ok := ds[1]; ok {
		e.h.cells[0] = 9
		e.grid[1][1] = 9
		fmt.Println("struct in struct:", ds[1].h.cells, ds[1].grid, e.h.cells, e.grid)
	}

	mm := map[string]map[string][2]int{"x": {"a": {1, 2}}}
	f, ok := mm["x"]["a"]
	f[0] = 9
	fmt.Println("map of maps:", mm, f, ok)

	if in, ok := mm["x"]; ok {
		in["b"] = [2]int{5, 6}
		i, ok := in["a"]
		i[1] = 9
		fmt.Println("inner map is shared:", mm, i, ok)
	}

	sl := map[string][]int{"s": {1, 2}}
	j, ok := sl["s"]
	j[0] = 9
	fmt.Println("slice is shared:", sl, ok)

	pa := map[string]*[2]int{"p": {1, 2}}
	q, ok := pa["p"]
	q[0] = 9
	fmt.Println("array pointer is shared:", *pa["p"], ok)

	in := map[string]any{"i": [2]int{1, 2}}
	u, ok := in["i"].([2]int)
	u[0] = 9
	fmt.Println("in an interface:", in, u, ok)
}

func misses() {
	m := fresh()
	v, ok := m["none"]
	v[0] = 9
	w, _ := m["none"]
	fmt.Println("miss:", v, w, ok, len(m))

	hs := map[int]holder{}
	h, ok := hs[1]
	h.cells[1] = 9
	again, _ := hs[1]
	fmt.Println("miss struct:", h.cells, again.cells, ok, len(hs))

	var none map[string][2][2]int
	n, ok := none["x"]
	n[1][1] = 9
	o, _ := none["x"]
	fmt.Println("nil map:", n, o, ok)
}

func functions() {
	m := fresh()
	a, ok := lookup(m, "a")
	a[0] = 9
	fmt.Println("named results:", m, a, ok)

	b, ok := find(m, "a")
	b[0] = 8
	fmt.Println("generic named results:", m, b, ok)

	c := core(table{"a": {1, 2}}, "a")
	c[0] = 7
	t := table{"a": {1, 2}}
	d := core(t, "a")
	d[1] = 6
	fmt.Println("generic over the map:", t, c, d)

	cc := &cache[string, [2]int]{m}
	e, ok := cc.get("b")
	e[0] = 5
	fmt.Println("generic type:", m, e, ok)

	hc := &cache[string, holder]{map[string]holder{"h": {cells: [2]int{1, 2}}}}
	f, ok := hc.get("h")
	f.cells[0] = 4
	fmt.Println("generic type over a struct:", hc.items["h"].cells, f.cells, ok)
}

func others() {
	var s sync.Map
	s.Store("a", [2]int{1, 2})
	v, ok := s.Load("a")
	a := v.([2]int)
	a[0] = 9
	again, _ := s.Load("a")
	fmt.Println("sync.Map:", again, a, ok)

	first, loaded := s.LoadOrStore("a", [2]int{5, 5})
	b := first.([2]int)
	b[1] = 9
	again, _ = s.Load("a")
	fmt.Println("sync.Map LoadOrStore:", again, b, loaded)

	m := fresh()
	for _, x := range m {
		x[0] = 99
	}
	var k string
	var x [2]int
	for k, x = range m {
		x[1] = len(k) + 50
	}
	// Named, so the loop stays a lowered loop, which this row tests.
	pairs := maps.All(m)
	for _, x := range pairs {
		x[0] = 98
	}
	// Named, so the loop stays a lowered loop, which this row tests.
	values := maps.Values(m)
	for x := range values {
		x[0] = 97
	}
	fmt.Println("range:", m, x[1])

	c := maps.Clone(m)
	y, _ := c["a"]
	y[0] = 96
	c["b"] = [2]int{0, 0}
	var keys []string
	for k := range c {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println("maps.Clone:", m, c, y, keys)

	rv := reflect.ValueOf(m)
	i := rv.MapIndex(reflect.ValueOf("a")).Interface().([2]int)
	i[0] = 95
	fmt.Println("reflect:", m, i)

	it := rv.MapRange()
	for it.Next() {
		z := it.Value().Interface().([2]int)
		z[0] = 94
	}
	fmt.Println("reflect range:", m)

	before := m["a"]
	delete(m, "a")
	before[0] = 93
	gone, ok := m["a"]
	fmt.Println("deleted:", m, before, gone, ok)
}

func main() {
	forms()
	chain()
	literals()
	received()
	asserted()
	values()
	misses()
	functions()
	others()
}
