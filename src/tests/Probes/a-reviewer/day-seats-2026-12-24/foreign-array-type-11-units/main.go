// A type defined over another package's array type.
package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"fa1/lib"
)

type MyKey lib.Key
type Again MyKey
type arr lib.Arr
type grid lib.Grid
type names lib.Names
type ptrs lib.Ptrs
type funcs lib.Funcs
type ints lib.Of[int]
type strs lib.Of[string]
type maps lib.Maps

func (k MyKey) Sum() int {
	t := 0
	for _, b := range k {
		t += int(b)
	}
	return t
}

func (k *MyKey) Bump() { k[0]++ }

func (a arr) Total() int { return a[0].N + a[1].N }

type holder struct {
	k MyKey
	a arr
	n int
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func u0001() string {
	k := MyKey{1, 2, 3, 4}
	var z MyKey
	sparse := MyKey{2: 9}
	r := fmt.Sprint(len(k), cap(k), len(z), z, sparse, k[3])
	for i, b := range k {
		r += fmt.Sprint(" ", i, b)
	}
	for i := range sparse {
		sparse[i] += byte(i)
	}
	return r + fmt.Sprint(sparse, len(arr{}), len(grid{}), len(grid{}[0]), len(names{}), len(ints{}))
}

func u0002() string {
	k := MyKey{1, 2, 3, 4}
	i := 4
	r := ""
	func() {
		defer func() { r += fmt.Sprint(recover(), "|") }()
		_ = k[i]
	}()
	func() {
		defer func() { r += fmt.Sprint(recover(), "|") }()
		i = -1
		k[i] = 1
	}()
	func() {
		defer func() { r += fmt.Sprint(recover(), "|") }()
		var a arr
		j := 2
		a[j].N = 1
	}()
	return r
}

func u0003() string {
	k := MyKey{1, 2, 3, 4}
	c := k
	c[0] = 100
	byValue := func(x MyKey) MyKey { x[1] = 200; return x }
	d := byValue(k)
	p := &k
	p[2] = 30
	h := holder{k: k, a: arr{{1, "a"}, {2, "b"}}}
	h2 := h
	h2.k[3] = 40
	h2.a[0].N = 10
	return fmt.Sprint(k, c, d, h.k, h2.k, h.a, h2.a, h.a.Total(), h2.a.Total())
}

func u0004() string {
	a, b := MyKey{1, 2, 3, 4}, MyKey{1, 2, 3, 4}
	c := MyKey{1, 2, 3, 5}
	x, y := arr{{1, "a"}, {2, "b"}}, arr{{1, "a"}, {2, "b"}}
	n1, n2 := names{"a", "b", "c"}, names{"a", "b", "d"}
	m := map[MyKey]string{a: "a", c: "c"}
	ma := map[arr]int{x: 1}
	h1, h2 := holder{k: a, a: x}, holder{k: b, a: y}
	var ia, ib any = a, b
	return fmt.Sprint(a == b, a != c, a == c, x == y, n1 == n2, n1 != n2, m[b], m[MyKey{1, 2, 3, 5}], len(m), ma[y], h1 == h2, ia == ib, ia == any(lib.Key{1, 2, 3, 4}), ia == any([4]byte{1, 2, 3, 4}))
}

func u0005() string {
	lk := lib.Key{1, 2, 3, 4}
	mk := MyKey(lk)
	back := lib.Key(mk)
	plain := [4]byte(mk)
	again := Again(mk)
	fromPlain := MyKey([4]byte{9, 8, 7, 6})
	mk[0] = 50
	la := lib.Arr{{1, "a"}, {2, "b"}}
	ma := arr(la)
	ma[1].S = "changed"
	return fmt.Sprint(lk, mk, back, plain, again, fromPlain, la, ma, lib.Arr(ma), [2]lib.Item(ma), MyKey(again) == MyKey(lk))
}

func u0006() string {
	lk := lib.Key{1, 2, 3, 4}
	mk := MyKey(lk)
	var s fmt.Stringer = lk
	_, isStringer := any(mk).(fmt.Stringer)
	_, ptrStringer := any(&mk).(fmt.Stringer)
	mk.Bump()
	pk := &mk
	pk.Bump()
	return fmt.Sprint(s, lk, mk, isStringer, ptrStringer, mk.Sum(), pk.Sum(), reflect.TypeOf(mk).NumMethod(), reflect.TypeOf(pk).NumMethod(), reflect.TypeOf(lk).NumMethod(), fmt.Sprintf(" %v %s %T %T %T", mk, lk, mk, Again{}, arr{}))
}

func u0007() string {
	k := MyKey{1, 2, 3, 4}
	s := k[:]
	s[0] = 10
	t := k[1:3]
	t[0] = 20
	n := copy(k[:], []byte{7, 7})
	lib.Fill((*lib.Key)(&k), 5)
	a := Again(k)
	a2 := a[2:]
	a2[0] = 6
	return fmt.Sprint(k, s, t, n, a, len(a2), cap(k[1:2]))
}

func u0008() string {
	g := grid{{1, 2, 3}, {4, 5, 6}}
	c := g
	c[1][2] = 60
	row := g[0]
	row[0] = 10
	g[0][1] = 20
	t := 0
	for _, r := range g {
		for _, v := range r {
			t += v
		}
	}
	return fmt.Sprint(g, c, row, t, g == grid{{1, 20, 3}, {4, 5, 6}}, len(g[1]), lib.Grid(g)[0])
}

func u0009() string {
	it := &lib.Item{N: 1, S: "p"}
	p := ptrs{it, nil}
	c := p
	c[0].N = 2
	f := funcs{func(x int) int { return x + 1 }}
	i := ints{1, 2, 3}
	s := strs{"a", "b"}
	m := maps{{"a": 1}, nil}
	mc := m
	mc[0]["b"] = 2
	i2 := i
	i2[0] = 9
	return fmt.Sprint(p[0].N, c[1] == nil, p == c, f[0](1), f[1] == nil, i, i2, s, len(s), i == ints{1, 2, 3}, lib.Of[int](i), len(m[0]), m[1] == nil, s[2] == "")
}

func u0010() string {
	k := MyKey{1, 2, 3, 4}
	v := reflect.ValueOf(k)
	a := arr{{1, "a"}, {2, "b"}}
	return fmt.Sprint(v.Kind(), v.Len(), v.Index(2), reflect.TypeOf(k).Elem(), reflect.TypeOf(a).Elem(), reflect.TypeOf(a).Len(), unsafe.Sizeof(k), unsafe.Sizeof(grid{}), reflect.TypeOf(k).Name(), reflect.TypeOf(k).ConvertibleTo(reflect.TypeOf(lib.Key{})), reflect.TypeOf(grid{}).Elem())
}

func u0011() string {
	ks := []MyKey{{1}, {2}}
	ks[0][3] = 9
	for _, k := range ks {
		k[0] = 100
	}
	for i := range ks {
		ks[i][1] = 50
	}
	mp := map[string]MyKey{"a": {1, 2}}
	v := mp["a"]
	v[0] = 7
	ch := make(chan arr, 1)
	x := arr{{1, "a"}}
	ch <- x
	x[0].N = 2
	got := <-ch
	pa := &arr{{5, "e"}}
	pa[1] = lib.Item{6, "f"}
	return fmt.Sprint(ks, mp, v, got, x, *pa, pa.Total())
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
}
