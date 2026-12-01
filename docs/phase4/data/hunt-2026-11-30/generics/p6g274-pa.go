package main

import (
	"errors"
	"fmt"
)

type Table[K comparable, T any] struct{ m map[K]T }

// 1: !ok || x, body does not read v
func (t *Table[K, T]) A(k K, eq func(T) bool) bool {
	if v, ok := t.m[k]; !ok || !eq(v) {
		return false
	}
	return true
}

// 2: !ok || x, body reads v on a miss
func (t *Table[K, T]) B(k K, eq func(T) bool) (r T) {
	if v, ok := t.m[k]; !ok || eq(v) {
		r = v
	}
	return
}

// 3: ok && x, else reads v
func (t *Table[K, T]) C(k K, eq func(T) bool) (r T) {
	if v, ok := t.m[k]; ok && eq(v) {
		return v
	} else {
		r = v
	}
	return
}

// 4: ok && x, no else
func (t *Table[K, T]) D(k K, eq func(T) bool) bool {
	if v, ok := t.m[k]; ok && eq(v) {
		return true
	}
	return false
}

// 5: (ok && x) || y, y reads v on a miss
func (t *Table[K, T]) E(k K, eq func(T) bool) bool {
	if v, ok := t.m[k]; ok && eq(v) || eq(v) {
		return true
	}
	return false
}

// 6: !ok && x, x reads v on a miss
func (t *Table[K, T]) F(k K, eq func(T) bool) bool {
	if v, ok := t.m[k]; !ok && eq(v) {
		return true
	}
	return false
}

// 7: ok || x, x reads v on a miss
func (t *Table[K, T]) G(k K, eq func(T) bool) bool {
	if v, ok := t.m[k]; ok || eq(v) {
		return true
	}
	return false
}

// 8: !ok || x, body captures v in a closure
func (t *Table[K, T]) H(k K, eq func(T) bool) func() T {
	if v, ok := t.m[k]; !ok || eq(v) {
		return func() T { return v }
	}
	return nil
}

// 9: !ok alone, else reads v
func (t *Table[K, T]) I(k K) (r T, found bool) {
	if v, ok := t.m[k]; !ok {
		return
	} else {
		return v, true
	}
}

// 10: !ok || x with else-if reading v
func (t *Table[K, T]) J(k K, eq func(T) bool) int {
	if v, ok := t.m[k]; !ok || eq(v) {
		return 1
	} else if eq(v) {
		return 2
	}
	return 3
}

// 11: (!ok || x) && y, y reads v on a miss
func (t *Table[K, T]) K(k K, eq func(T) bool) bool {
	if v, ok := t.m[k]; (!ok || eq(v)) && eq(v) {
		return true
	}
	return false
}

// 12: ok && x || !ok: a miss reaches the body
func (t *Table[K, T]) L(k K, eq func(T) bool) (r T) {
	if v, ok := t.m[k]; ok && eq(v) || !ok {
		r = v
	}
	return
}

type S struct{ a [2]int }
type NA [2]int
type MyInt int

func b1() (_ [2]int, n int)       { n = 1; return }
func b2[T any]() (_ T, err error) { return }
func b3() (_ *int, _ string, _ error, _ map[string]int, _ []int, _ func(), _ struct{ a [2]int }, _ any) {
	return
}
func b4() (_ [2][2]int)        { return }
func (s S) b5() (_ S, ok bool) { ok = true; return }
func b6() (_ [2]int, err error) {
	defer func() { err = errors.New("d") }()
	return
}
func b7[T any]() (_ []T, _ [2]T, _ map[string]T) { return }
func b8() (_ NA, _ MyInt, _ S)                   { return }
func b9() (_, _ [2]int)                          { return }

func main() {
	t := &Table[string, [2]int]{m: map[string][2]int{"a": {1, 2}}}
	eq := func(v [2]int) bool { return len(v) == 2 && v[0] == 1 }
	fmt.Println(t.A("a", eq), t.A("z", eq))
	fmt.Println(t.B("a", eq), t.B("z", eq))
	fmt.Println(t.C("a", eq), t.C("z", eq))
	fmt.Println(t.D("a", eq), t.D("z", eq))
	fmt.Println(t.E("a", eq), t.E("z", eq))
	fmt.Println(t.F("a", eq), t.F("z", eq))
	fmt.Println(t.G("a", eq), t.G("z", eq))
	fmt.Println(t.H("a", eq)(), t.H("z", eq)())
	fmt.Println(t.I("a"))
	fmt.Println(t.I("z"))
	fmt.Println(t.J("a", eq), t.J("z", eq))
	fmt.Println(t.K("a", eq), t.K("z", eq))
	fmt.Println(t.L("a", eq), t.L("z", eq))
	fmt.Println(b1())
	fmt.Println(b2[[2]int]())
	p, s, e, m, sl, f, st, a := b3()
	fmt.Println(p == nil, s == "", e, m == nil, sl == nil, f == nil, st, a)
	fmt.Println(b4())
	fmt.Println(S{}.b5())
	fmt.Println(b6())
	x, y, z := b7[[2]int]()
	fmt.Println(x == nil, y, z == nil)
	fmt.Println(b8())
	fmt.Println(b9())
	lit := func() (_ [2]int, n int) { n = 2; return }
	fmt.Println(lit())
}
