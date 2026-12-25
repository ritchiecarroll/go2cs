#!/bin/bash
# usage: mkarr.sh <srcroot> <newshapes> <control> <control2>   writes the three C1 foreign-array probes
R=$1; A=$2; B=$3; C=$4
cd $R || exit 1
for p in $A $B $C; do test -e $p && { echo "$p exists"; exit 1; }; done
mk() {
mkdir -p $1/lib $1/mid && printf "module $1\n\ngo 1.26\n" > $1/go.mod && printf 'lib\nmid\n.\n' > $1/order.txt
cat > $1/lib/lib.go <<'EOF'
package lib

type Key [4]byte
type Grid [2][2]int
type Pair[T any] [2]T
type Names [3]string
type Chain Key
type Ptrs [2]*int

func (k Key) Sum() (n int) {
	for _, b := range k {
		n += int(b)
	}
	return
}
func (k *Key) Set(i int, b byte) { k[i] = b }
func Make(b byte) Key            { return Key{b, b + 1, b + 2, b + 3} }
func (c Chain) First() byte      { return c[0] }
EOF
cat > $1/mid/mid.go <<EOF
package mid

import "$1/lib"

type Mid lib.Key

func (m Mid) Twice() Mid {
	for i := range m {
		m[i] *= 2
	}
	return m
}

func (m *Mid) Bump() { m[0]++ }
EOF
}
mk $A; mk $B; mk $C
cat > $B/main.go <<'EOF'
package main

import (
	"fmt"

	"@N@/lib"
	"@N@/mid"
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
EOF
cat > $C/main.go <<'EOF'
package main

import (
	"fmt"

	"@N@/lib"
	"@N@/mid"
)

type MyKey lib.Key
type Far mid.Mid
type MyChain lib.Chain
type MyPair lib.Pair[int]
type GenOver[T any] lib.Pair[T]

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func main() {
	lk := lib.Make(1)
	k := MyKey(lk)
	lk.Set(0, 9)
	back := lib.Key(k)
	k[1] = 8
	line(1, lk, k, back, lib.Key(k).Sum(), back.Sum(), MyKey(back) == k, lib.Key(k) == lk)

	m := mid.Mid(lk)
	f := Far(m)
	m.Bump()
	f[3] = 0
	line(2, m, f, mid.Mid(f).Twice(), Far(m.Twice()), lib.Key(m), MyKey(lib.Key(mid.Mid(f))))

	c := MyChain(lib.Chain(lk))
	lc := lib.Chain(c)
	c[0] = 4
	line(3, c, lc, lc.First(), lib.Chain(c).First(), lib.Key(lib.Chain(c)).Sum())

	p := lib.Pair[int]{1, 2}
	mp := MyPair(p)
	p[0] = 5
	g := GenOver[int](p)
	g[1] = 6
	gs := GenOver[string]{"x", "y"}
	line(4, p, mp, g, lib.Pair[int](mp), lib.Pair[int](g), gs, lib.Pair[string](gs)[1], len(gs))
}
EOF
cat > $A/main.go <<'EOF'
package main

import (
	"fmt"

	"@N@/lib"
	"@N@/mid"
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
EOF
for p in $A $B $C; do sed -i "s/@N@/$p/g" $p/main.go; done
