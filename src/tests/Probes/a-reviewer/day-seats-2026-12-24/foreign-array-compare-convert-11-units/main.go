// A type over another package's array compared with the unnamed array, and converted to and from it.
package main

import (
	"fmt"

	"fc1/dep"
)

type local dep.Grid

type chain dep.Board

type own [2]int

type ownChain own

type myKey dep.Key

type holder struct {
	L local
	C chain
	U [2]int
}

type nested struct {
	H    holder
	List [2]local
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func takes(l local) int            { return l[0]*10 + l[1] }
func takesU(u [2]int) int          { return u[0]*10 + u[1] }
func gives(u [2]int) local         { return u }
func givesU(l local) [2]int        { return l }
func eq[T comparable](a, b T) bool { return a == b }

// u0001: == and != both ways round.
func u0001() string {
	l, u, v := local{1, 2}, [2]int{1, 2}, [2]int{1, 3}
	return fmt.Sprint(l == u, u == l, l != u, u != l, l == v, v == l, l != v, v != l, local(u) == l, [2]int(l) == u, l == local(v), [2]int(l) != v)
}

// u0002: the chain, local over dep.Board over dep.Grid.
func u0002() string {
	c, u, v := chain{1, 2}, [2]int{1, 2}, [2]int{2, 1}
	b, g := dep.Board(c), dep.Grid{1, 2}
	return fmt.Sprint(c == u, u == c, c != u, c == v, v != c, b == u, u == b, g == u, u == g, g != v, dep.Board(c) == b, dep.Grid(b) == g, dep.Grid(dep.Board(c)) == g, chain(g) == c, chain(u) == c, [2]int(c) == u, dep.Same(g, u), dep.SameBoard(b, v), dep.Grid(c).Sum())
}

// u0003: a switch.
func u0003() string {
	l, u := local{1, 2}, [2]int{1, 2}
	r := ""
	switch l {
	case [2]int{2, 1}:
		r += "a"
	case u:
		r += "b"
	default:
		r += "c"
	}
	switch u {
	case l:
		r += "d"
	default:
		r += "e"
	}
	switch c := (chain{3, 4}); c {
	case u, [2]int{3, 4}:
		r += "f"
	default:
		r += "g"
	}
	for _, x := range []any{l, u, chain{1, 2}, dep.Grid{1, 2}, dep.Board{1, 2}, own{1, 2}, &l, myKey{}} {
		switch y := x.(type) {
		case [2]int:
			r += fmt.Sprint(" u", y == l)
		case local:
			r += fmt.Sprint(" l", y == u)
		case chain:
			r += fmt.Sprint(" c", y == u)
		case dep.Grid:
			r += fmt.Sprint(" g", y == u)
		case dep.Board:
			r += fmt.Sprint(" b", u == y)
		case own:
			r += fmt.Sprint(" o", u == y)
		case *local:
			r += fmt.Sprint(" p", *y == u)
		default:
			r += " -"
		}
	}
	return r
}

// u0004: through a pointer.
func u0004() string {
	l, u := local{1, 2}, [2]int{1, 2}
	pl, pu := &l, &u
	a := fmt.Sprint(*pl == u, u == *pl, l == *pu, *pu != l, *pl == *pu)
	q := (*[2]int)(pl)
	q[0] = 9
	pc := (*chain)(pu)
	pc[1] = 8
	back := (*local)(q)
	return a + fmt.Sprint(" ", l, u, *q == u, *pc == u, local(*pc) == l, *back == l, back == pl, *q == [2]int{9, 2}, l == [2]int{9, 2}, u == chain{1, 8})
}

// u0005: a map key.
func u0005() string {
	l, u := local{1, 2}, [2]int{1, 2}
	m := map[local]string{{1, 2}: "a", {3, 4}: "b"}
	mu := map[[2]int]string{u: "x", {5, 6}: "y"}
	mc := map[chain]int{chain(u): 1}
	m[[2]int{7, 8}] = "c"
	mu[l] += "+"
	mc[u]++
	_, ok := m[[2]int{3, 4}]
	_, no := mu[local{9, 9}]
	return fmt.Sprint(m[u], m[l], m[local(u)], mu[l], mu[[2]int(l)], mc[u], mc[chain{1, 2}], len(m), len(mu), ok, no, m[[2]int{7, 8}])
}

// u0006: inside a struct and an array.
func u0006() string {
	l, u := local{1, 2}, [2]int{1, 2}
	h1 := holder{L: l, C: chain{3, 4}, U: u}
	h2 := holder{L: u, C: [2]int{3, 4}, U: l}
	h3 := holder{L: local{1, 2}, C: chain{3, 5}, U: [2]int{1, 2}}
	n1 := nested{h1, [2]local{{1, 2}, u}}
	n2 := nested{h2, [2]local{l, {1, 2}}}
	return fmt.Sprint(h1 == h2, h1 == h3, h1 != h3, h1.L == h1.U, h1.U == h2.L, h1.C == u, h3.C != [2]int{3, 4}, n1 == n2, n1.List[0] == n2.List[1], n1.List == [2]local{u, u}, [2][2]int{u, u} == [2][2]int{l, [2]int(l)})
}

// u0007: a type of the own package over its own array, the same comparisons.
func u0007() string {
	o, oc, u := own{1, 2}, ownChain{1, 2}, [2]int{1, 2}
	return fmt.Sprint(o == u, u == o, oc == u, u != oc, own(oc) == o, ownChain(u) == oc, [2]int(oc) == u, o == [2]int{1, 3}, eq(o, own(u)), eq[own](o, u), eq[[2]int](oc, u))
}

// u0008: where Go converts without a word.
func u0008() string {
	l, u := local{1, 2}, [2]int{3, 4}
	var l2 local = u
	var u2 [2]int = l
	ch := make(chan local, 1)
	ch <- u
	ls := append([]local{}, u, l)
	us := append([][2]int{l}, u)
	l2[0], u2[0] = 7, 8
	f := func() (local, [2]int) { return u, l }
	a, b := f()
	return fmt.Sprint(l, u, l2, u2, takes(u), takesU(l), gives(u), givesU(l), <-ch, ls, us, a, b, gives(u) == u, givesU(l) == l, takes(givesU(l)), eq(l, local(u)), eq[local](l, [2]int{1, 2}), eq[[2]int](l, u))
}

// u0009: a literal on either side, and an interface.
func u0009() string {
	l, u := local{1, 2}, [2]int{1, 2}
	r := fmt.Sprint(l == [2]int{1, 2}, [2]int{1, 2} == l, l == (local{1, 2}), [...]int{1, 2} == l, l != [2]int{}, any(l) == any(u), any(l) == any(local(u)), any(u) == any([2]int(l)), any(chain(u)) == any(l))
	if l == ([2]int{1, 2}) && ([2]int{1, 2}) == l {
		r += " if"
	}
	for i := 0; l != [2]int{4, 2}; i++ {
		l[0]++
	}
	return r + fmt.Sprint(" ", l)
}

// u0010: a copy at each conversion, and the key type over bytes.
func u0010() string {
	l := local{1, 2}
	x := [2]int(l)
	x[0] = 5
	y := local(x)
	y[1] = 6
	c := chain(x)
	c[0] = 7
	k := myKey{1, 2, 3, 4}
	kb := [4]byte(k)
	kb[0] = 9
	sum := 0
	for i, v := range l {
		sum += i * v
	}
	return fmt.Sprint(l, x, y, c, k, kb, k == [4]byte{1, 2, 3, 4}, [4]byte{9, 2, 3, 4} == myKey(kb), k != kb, len(k), k[1:3], sum, dep.Key(k) == [4]byte{1, 2, 3, 4}, string(kb[:]) == "\t\x02\x03\x04")
}

// u0011: lists and maps of the type written without the element's type.
func u0011() string {
	u := [2]int{1, 2}
	ls := []local{{1}, u, {1: 2}}
	cs := []chain{{3}, u}
	m := map[string]local{"a": {1, 2}, "b": u}
	ks := []myKey{{1, 2}, {3: 4}}
	ps := []*local{{5, 6}, {}}
	ls[1][0] = 9
	return fmt.Sprint(ls, cs, m, ks, *ps[0], ps[1][1], u, ls[0] == [2]int{1, 0}, cs[1] == u, m["b"] == u, [2]local{{4}, 1: {5}})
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
