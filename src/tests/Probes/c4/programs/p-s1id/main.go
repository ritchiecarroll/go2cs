package main

import (
	"fmt"
	"unsafe"
)

type up = unsafe.Pointer

func main() {
	k := [2][3]byte{{1, 2, 3}, {4, 5, 6}}
	a := (*[3][2]byte)(up(&k))
	b := (*[3][2]byte)(up(&k))
	c := (*[2][2]byte)(up(&k))
	f := (*[6]byte)(up(&k))
	f2 := (*[6]byte)(up(&k[0][0]))
	r := &k[0]
	back := (*[2][3]byte)(up(a))
	fmt.Println("typed", a == b, back == &k, f == f2)
	fmt.Println("iface1", any(a) == any(b), any(back) == any(&k), any(f) == any(f2))
	fmt.Println("iface2", any(a) == any(&k), any(&k) == any(a), any(c) == any(&k), any(&k) == any(c), any(a) == any(c), any(c) == any(a))
	fmt.Println("iface3", any(f) == any(r), any(r) == any(f), any(f2) == any(r), any(r) == any(f2))
	m := map[any]int{a: 1, c: 2, &k: 3, f: 4, r: 5}
	fmt.Println("map", len(m), m[b], m[back], m[c], m[f], m[r])
	fmt.Println("ptr", up(a) == up(&k), up(f2) == up(&k[0][0]), uintptr(up(a)) == uintptr(up(&k)))
	mt := map[*[3][2]byte]int{a: 1}
	mt[b]++
	fmt.Println("tmap", mt[a], len(mt))
	s := [32]byte{}
	x, y := (*[16]byte)(up(&s)), (*[16]byte)(s[:])
	fmt.Println("short", x == y, any(x) == any(y), any(x) == any(&s), any(&s) == any(x), any((*[32]byte)(up(x))) == any(&s))
	w := [4]string{"a", "b", "c", "d"}
	p, q := (*[2]string)(up(&w)), (*[2]string)(w[:])
	fmt.Println("strings", p == q, any(p) == any(q), any(p) == any(&w), len(map[any]bool{p: true, q: true, &w: true}), p[1], len(p))
	z := [2][2]string{{"a", "b"}, {"c", "d"}}
	z1 := (*[1][2]string)(up(&z))
	z1[0][1] = "B"
	fmt.Println("nested", len(z1), z, any(z1) == any(&z), any((*[2][2]string)(up(z1))) == any(&z))
}
