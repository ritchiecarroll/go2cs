package main

import (
	"fmt"

	"P3BB/lib"
	"P3BB/mid"
)

type MyKey lib.Key
type MyGrid lib.Grid
type MyPair lib.Pair[int]
type MyNames lib.Names
type Far mid.Mid
type MyChain lib.Chain
type Own [4]byte
type OwnOver Own

type rec struct {
	k MyKey
	n int
}

func (k MyKey) total() (n int) {
	for _, b := range k {
		n += int(b)
	}
	return
}
func (k *MyKey) put(i int, b byte) { k[i] = b }

func line(n int, vs ...any)             { fmt.Println(append([]any{n}, vs...)...) }
func eq(k MyKey, a [4]byte) bool        { return k == a }
func ne(a [4]byte, k MyKey) bool        { return a != k }
func change(k MyKey) MyKey              { k[3] = 77; return k }
func farEq(f Far, a [4]byte) bool       { return f == a }
func gridEq(g MyGrid, a [2][2]int) bool { return g == a }

func main() {
	var k MyKey
	k[0] = 1
	k2 := k
	k2[1] = 5
	line(1, k, k2, k == k2, len(k), cap(k), k.total(), k2.total())

	a := [4]byte{1, 0, 0, 0}
	hit := "none"
	switch k {
	case a:
		hit = "a"
	}
	line(2, k == a, a == k, k != a, k2 == a, k == [4]byte{1}, eq(k, a), ne(a, k2), hit)

	m := map[MyKey]int{k: 1, k2: 2}
	m[MyKey{1}]++
	r1, r2 := rec{k, 1}, rec{k, 1}
	r2.k[2] = 3
	line(3, len(m), m[k], m[MyKey{1, 5}], r1 == r2, r1.k == a, r2.k == a, r2.k)

	var g MyGrid
	g[1][0] = 3
	row := g[1]
	row[1] = 9
	g2 := g
	g2[0][0] = 4
	line(4, g, row, g2, g == g2, gridEq(g, [2][2]int{{0, 0}, {3, 0}}), g[1] == [2]int{3, 0})

	n := MyNames{"a", "b", "c"}
	seen := ""
	for i, s := range n {
		seen += fmt.Sprint(i, s)
	}
	f := Far{1, 2, 3, 4}
	var mp MyPair
	mp[1] = 4
	c := MyChain{9}
	line(5, n == [3]string{"a", "b", "c"}, seen, farEq(f, [4]byte{1, 2, 3, 4}), f == [4]byte{1}, mp == [2]int{0, 4}, mp, c == [4]byte{9}, c[0])

	o := Own{1, 2, 3, 4}
	b := [4]byte(o)
	b[0] = 50
	oo := OwnOver(b)
	b[1] = 60
	o2 := Own(oo)
	oo[2] = 70
	line(6, o, b, oo, o2, o == [4]byte{1, 2, 3, 4}, oo == b, Own(b) == o2)

	p := &k
	p[2] = 7
	p.put(3, 8)
	changed := change(k)
	s := k[:]
	s[0] = 6
	line(7, k, *p == [4]byte{6, 0, 7, 8}, (*p)[2], changed, len(s), k.total())

	ar := [2]MyKey{k, k2}
	ar[0][0] = 0
	var x any = k
	_, isKey := x.(MyKey)
	_, isArr := x.([4]byte)
	_, isLib := x.(lib.Key)
	kind := "?"
	switch x.(type) {
	case [4]byte:
		kind = "array"
	case lib.Key:
		kind = "lib"
	case MyKey:
		kind = "mine"
	}
	line(8, ar, k[0], x == any(k), x == any(a), isKey, isArr, isLib, kind, fmt.Sprintf("%T %v", k, k))

	lk := lib.Make(1)
	lk2 := lk
	lk2.Set(0, 9)
	la := [4]byte{1, 2, 3, 4}
	fromArr := lib.Key(la)
	la[0] = 8
	md := mid.Mid(la)
	md.Bump()
	line(9, lk == [4]byte{1, 2, 3, 4}, lk.Sum(), lk2.Sum(), lk == la, fromArr, la, md, md.Twice(), [4]byte(lk) == [4]byte{1, 2, 3, 4})
}
