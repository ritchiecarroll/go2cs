package main

import (
	"fmt"

	"fa4/lib"
	"fa4/mid"
)

type A lib.Key
type B A
type M2 mid.K3
type M3 M2
type GI lib.Arr[int]
type GS lib.Arr[lib.Strs]
type G[T any] lib.Arr[T]
type Ptrs lib.Ptrs
type Funcs lib.Funcs
type Anys lib.Anys
type Maps lib.Maps
type Strs lib.Strs
type Hid lib.Hid
type Meth lib.Meth
type Chans lib.Chans
type Empty lib.Empty
type Structs lib.Structs
type Al = lib.Key
type OverAl Al

func (m Meth) Length() int { return -1 }

type S struct {
	K A
	M Meth
	G G[string]
}

func byVal(a [4]byte)          { a[0] = 99 }
func ret(a A) [4]byte          { return [4]byte(a) }
func implicit(a A) [4]byte     { return a }
func back(u [4]byte) A         { return u }
func gen[T ~[4]byte](t T) byte { t[1] = 5; return t[1] + 1 }
func many(as ...A) int         { return len(as) }

func main() {
	u := [4]byte{1, 2, 3, 4}
	a, b, m2, m3, oa := A(u), B(u), M2(u), M3(u), OverAl(u)
	u[0] = 50
	fmt.Println(a, b, m2, m3, oa, a == A(b), M3(m2) == m3, [4]byte(b) == [4]byte(m3), b == u, u == m2)
	byVal([4]byte(a))
	byVal(a)
	x, y, z := ret(a), implicit(a), back(u)
	x[1], y[1], z[1] = 60, 61, 62
	fmt.Println(a, x, y, z, u, gen(a), gen(b), gen(m3), a, many(a, u, A{1}, [4]byte{2}))

	s := S{K: u, M: [2]int{1, 2}, G: [2]string{"a", "b"}}
	u[1] = 70
	s.K[2] = 71
	fmt.Printf("%v %+v %T\n", u, s, s.G)
	s.K, s.M = [4]byte{7}, [2]int{8, 9}
	fmt.Println(s, s.M.Length(), len(s.M), lib.Meth(s.M).Len())

	n := 3
	gi, gs, g := GI([2]int{1, 2}), GS([2]lib.Strs{{"p"}, {"q", "r"}}), G[float64]([2]float64{1.5})
	fmt.Println(gi, gs, g, [2]int(gi), [2]lib.Strs(gs), [2]float64(g), gi == [2]int{1, 2})
	p := Ptrs([2]*int{&n, nil})
	*[2]*int(p)[0] = 4
	f := Funcs([2]func() int{func() int { return n }, nil})
	fmt.Println(n, [2]func() int(f)[0](), f[1] == nil)
	an := Anys([2]any{1, "x"})
	mp := Maps([2]map[string]int{{"a": 1}, nil})
	[2]map[string]int(mp)[0]["b"] = 2
	st := Strs([2]string{"s", "t"})
	ch := Chans([2]chan int{make(chan int, 1)})
	[2]chan int(ch)[0] <- 6
	fmt.Println(an, [2]any(an), mp, st, [2]string(st), <-ch[0], an == [2]any{1, "x"}, Hid(lib.MakeHid(3)))
	em, sx := Empty([0]int{}), Structs([2]struct{ A int }{{1}, {2}})
	ux := [2]struct{ A int }(sx)
	ux[0].A = 9
	fmt.Println(em, sx, ux, sx != ux, em == [0]int{})

	l := []A{{1}, u, {2: 3}}
	l[1][3] = 80
	mm := map[string]S{"k": {K: A{5}, M: Meth{6}}, "l": {K: [4]byte{6}}}
	gg := []G[int]{{1, 2}, {3}}
	nest := map[string][]A{"n": {{1}, {2}}}
	ap := append(l, A{4}, u)
	pp := &[]*B{{1}, {2}}
	var np *A
	fmt.Println(l, u, mm, gg, nest, ap, *(*pp)[1], np == nil)
	for i, k := range [2]A{{1}, {2}} {
		fmt.Print(i, k[0], " ")
	}
	var i any = a
	_, isA := i.(A)
	_, isU := i.([4]byte)
	fmt.Println(isA, isU, i == any(A(u)), i == any(u))
	sl := a[:]
	sl[0] = 33
	q := (*[4]byte)(&a)
	q[1] = 34
	r := (*A)(q)
	r[2] = 35
	c := make(chan A, 2)
	c <- u
	c <- [4]byte{1}
	v := <-c
	v[0] = 0
	fmt.Println(a, u, v, <-c, func() A { return [4]byte{3} }())
	switch u {
	case [4]byte(a):
		fmt.Println("a")
	case v:
		fmt.Println("v")
	default:
		fmt.Println("none")
	}
}
