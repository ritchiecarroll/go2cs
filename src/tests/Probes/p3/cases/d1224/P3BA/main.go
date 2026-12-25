package main

import (
	"fmt"

	"P3BA/lib"
	"P3BA/mid"
)

type MyKey lib.Key
type MyGrid lib.Grid
type MyPair lib.Pair[int]
type MyNames lib.Names
type Far mid.Mid
type MyChain lib.Chain
type MyPtrs lib.Ptrs
type GenOver[T any] lib.Pair[T]

type rec struct {
	K MyKey
	A [4]byte
}

func (k MyKey) total() (n int) {
	for _, b := range k {
		n += int(b)
	}
	return
}

func line(n int, vs ...any)      { fmt.Println(append([]any{n}, vs...)...) }
func takeKey(k MyKey) MyKey      { k[0] = 99; return k }
func takeArr(a [4]byte) [4]byte  { a[0] = 98; return a }
func retKey(a [4]byte) MyKey     { return a }
func retArr(k MyKey) [4]byte     { return k }
func retGrid(a [2][2]int) MyGrid { return a }
func keys(ks ...MyKey) (n int) {
	for _, k := range ks {
		n += k.total()
	}
	return
}

func main() {
	k := MyKey{1, 2, 3, 4}
	b := [4]byte(k)
	b[0] = 10
	k3 := MyKey(b)
	b[1] = 20
	k3[2] = 30
	line(1, k, b, k3, [4]byte(k) == [4]byte{1, 2, 3, 4}, MyKey(b) == k3, k == MyKey([4]byte{1, 2, 3, 4}), MyKey(b).total(), len([4]byte(k)))

	a := [4]byte{5, 6, 7, 8}
	var k4 MyKey = a
	a[0] = 50
	var a2 [4]byte = k4
	k4[1] = 60
	a2[2] = 70
	k4 = a2
	a2[3] = 80
	line(2, a, k4, a2)

	a = [4]byte{1, 1, 1, 1}
	t1 := takeKey(a)
	t2 := takeArr(k)
	r1 := retKey(a)
	a[1] = 2
	r1[2] = 3
	r2 := retArr(k)
	r2[3] = 9
	line(3, a, t1, k, t2, r1, r2, keys(a, k, r1), keys([4]byte{1}, MyKey{2}))

	ch := make(chan MyKey, 2)
	ca := make(chan [4]byte, 1)
	ch <- a
	a[0] = 40
	ca <- k
	k[0] = 41
	got := <-ch
	gotA := <-ca
	line(4, a, k, got, gotA)

	ks := []MyKey{{1}, {2}}
	ks = append(ks, a, [4]byte{3})
	mm := map[string]MyKey{"a": {1, 2}, "b": a}
	rc := rec{K: a, A: k}
	two := [2]MyKey{a, {7}}
	as := [][4]byte{k, {8}}
	a[3] = 44
	k[3] = 45
	line(5, ks, mm["a"], mm["b"], rc, two, as, rc.K == rec{a, a}.K, rc.A == [4]byte(k))

	var g MyGrid = [2][2]int{{1, 2}, {3, 4}}
	ga := [2][2]int(g)
	ga[0][0] = 9
	g2 := retGrid(ga)
	ga[1][1] = 8
	g2[0][1] = 7
	line(6, g, ga, g2, MyGrid(ga) == g2, [2][2]int(g)[1] == [2]int{3, 4})

	n := MyNames([3]string{"a", "b", "c"})
	na := [3]string(n)
	na[0] = "z"
	f := Far([4]byte{1, 2, 3, 4})
	fa := [4]byte(f)
	fa[0] = 6
	md := mid.Mid(fa)
	var f2 Far = fa
	fa[1] = 5
	c := MyChain([4]byte{9})
	var ca2 [4]byte = c
	ca2[0] = 1
	line(7, n, na, f, fa, md, f2, f2 == fa, c, ca2, lib.Chain(c).First())

	pr := [2]int{1, 2}
	mp := MyPair(pr)
	pr[0] = 3
	back := [2]int(mp)
	mp[1] = 4
	gs := GenOver[string]([2]string{"x", "y"})
	var gi GenOver[int] = pr
	pr[1] = 5
	var sa [2]string = gs
	sa[0] = "w"
	line(8, pr, mp, back, gs, gi, sa)

	x, y := 1, 2
	ptrs := MyPtrs([2]*int{&x, &y})
	*ptrs[0] = 5
	pa := [2]*int(ptrs)
	*pa[1] = 6
	pa[0] = nil
	var e any = [4]byte(k)
	_, isArr := e.([4]byte)
	_, isKey := e.(MyKey)
	var e2 any = MyKey(a)
	_, isKey2 := e2.(MyKey)
	line(9, x, y, ptrs[0] != nil, isArr, isKey, isKey2, e == any(b), any(MyKey(a)) == e2, fmt.Sprintf("%T %T", e, e2))

	sum := 0
	for i, v := range [4]byte(k) {
		sum += i * int(v)
	}
	fn := func() MyKey { return a }
	fk := fn()
	a[2] = 46
	hit := "none"
	switch [4]byte(fk) {
	case a:
		hit = "a"
	case b:
		hit = "b"
	default:
		hit = "old a"
	}
	line(10, sum, fk, a, hit, MyKey(a) != fk, [4]byte(fk) != a)
}
