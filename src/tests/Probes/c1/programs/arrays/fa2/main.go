package main

import (
	"fmt"

	"fa2/lib"
)

type MyKey lib.Key
type MyGrid lib.Grid
type MyItems lib.Items

func (k MyKey) First() byte { return k[0] }

type own [3]int
type MyOwn own

func take(a [4]byte) byte { return a[3] }

func main() {
	mk := MyKey{1, 2, 3, 4}
	plain := [4]byte(mk)
	plain[0] = 9
	fmt.Println(mk, plain, take([4]byte(mk)))
	back := MyKey(plain)
	back[1] = 8
	fmt.Printf("%T %v %v %v\n", back, back, plain, back.First())
	lk := lib.Key(back)
	fmt.Printf("%T %v %v\n", lk, lk, MyKey(lk) == back)
	g := MyGrid([2][2]int{{1, 2}, {3, 4}})
	un := [2][2]int(g)
	un[0][0] = 7
	fmt.Printf("%T %v %v\n", g, g, un)
	it := MyItems([2]lib.Item{{1}, {2}})
	ui := [2]lib.Item(it)
	ui[1].N = 5
	fmt.Printf("%T %v %v\n", it, it, ui)

	ks := []MyKey{{1}, {2, 3}}
	m := map[string]MyKey{"a": {1, 2}, "b": {3: 7}}
	mk2 := map[MyKey]int{{1}: 10, {2}: 20}
	ar := [2]MyKey{{5}, 1: {6}}
	gs := []MyGrid{{{1, 2}, {3}}, {}}
	is := []MyItems{{{1}, {N: 2}}}
	ps := []*MyKey{{1}, {2}}
	fmt.Println(ks, m, mk2[MyKey{1}], mk2[MyKey{2}], ar, gs, is, *ps[1], len(ps[0]))
	var v MyKey = [4]byte{1, 1, 1, 1}
	var u [4]byte = v
	fmt.Println(v, u, v == [4]byte{1, 1, 1, 1}, u == v)
	mo := MyOwn([3]int{1, 2, 3})
	fmt.Println(mo, [3]int(mo), []MyOwn{{1}, {2}})
	p := (*[4]byte)(&mk)
	p[2] = 42
	fmt.Println(mk)
}
