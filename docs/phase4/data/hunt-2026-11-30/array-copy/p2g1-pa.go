package main

import "fmt"

func pick[T any](x T, n int) T { return x }

// 1: a later argument of the call that holds the last read writes the caller's array
func laterArg[T any](x T, mut func() int) T { return pick(x, mut()) }

func store[T any](dst *T, v T) { *dst = v }

// 2: a deferred call holds the last read; a later call writes the caller's array
func deferred[T any](x T, out *T, mut func()) {
	defer store(out, x)
	mut()
}

// 3: a bound local, last read in a call whose later argument writes the source
func bindLater[T any](s []T, mut func() int) T {
	v := s[0]
	return pick(v, mut())
}

// 4: the last read on the right of a store whose later operand writes the caller's array
func storeLater[T any](x T, out []T, mut func() int) {
	out[0], out[1] = x, pick(out[1], mut())
}

type holder struct{ v any }

// 5: boxing into an interface at a store
func putMap[T any](m map[string]any, x T) { m["k"] = x }
func putPtr[T any](p *any, x T)           { *p = x }
func putField[T any](h *holder, x T)      { h.v = x }
func putSend[T any](ch chan any, x T)     { ch <- x }
func putAppend[T any](s []any, x T) []any { return append(s, x) }
func putElem[T any](s []any, x T)         { s[0] = x }

// 6: binding forms, then a return of the local
func viaCommaOk[K comparable, T any](m map[K]T, k K) T { v, ok := m[k]; _ = ok; return v }
func viaAssert[T any](a any) T                         { v := a.(T); return v }
func viaAssertOk[T any](a any) T                       { v, ok := a.(T); _ = ok; return v }
func viaDeref[T any](p *T) T                           { v := *p; return v }
func viaVar[T any](s []T) T                            { var v T = s[0]; return v }
func viaVar2[T any](s []T) T                           { var v = s[0]; return v }
func viaRange[T any](s []T) (r T) {
	for _, v := range s {
		r = v
	}
	return
}
func viaRangeRet[T any](s []T) T {
	for _, v := range s {
		return v
	}
	var z T
	return z
}
func viaSwitch[T any](a any) T {
	switch v := a.(type) {
	case T:
		return v
	}
	var z T
	return z
}
func viaTuple[T any](s []T) (T, T) { a, b := s[0], s[1]; return a, b }
func viaReassign[T any](s []T) T   { v := s[0]; v = s[1]; return v }
func viaIf[T any](s []T) T {
	if v := s[0]; len(s) > 0 {
		return v
	}
	var z T
	return z
}

// 7: a concrete pointer or slice writes the source between the bind and its read
func concretePtr[T comparable](s []T, p *[2]int, want T) bool {
	v := s[0]
	p[0] = 9
	return v == want
}
func concreteSlice[T comparable](s []T, raw []int, want T) bool {
	v := s[0]
	raw[0] = 9
	return v == want
}
func assertWrite[T comparable](s []T, want T) bool {
	v := s[0]
	if p, ok := any(&s[0]).(*[2]int); ok {
		p[0] = 9
	}
	return v == want
}
func paramConcretePtr[T comparable](x T, p *[2]int, want T) bool {
	p[0] = 9
	return x == want
}

func main() {
	a := [2]int{1, 2}
	fmt.Println(laterArg(a, func() int { a[0] = 9; return 0 }), a)

	b := [2]int{1, 2}
	var out [2]int
	deferred(b, &out, func() { b[0] = 9 })
	fmt.Println(out, b)

	s := [][2]int{{1, 2}, {3, 4}}
	fmt.Println(bindLater(s, func() int { s[0][0] = 9; return 0 }), s)

	c := [2]int{1, 2}
	o := make([][2]int, 2)
	storeLater(c, o, func() int { c[0] = 9; return 0 })
	fmt.Println(o, c)

	d := [2]int{1, 2}
	m := map[string]any{}
	var pa any
	h := &holder{}
	ch := make(chan any, 1)
	es := make([]any, 1)
	putMap(m, d)
	putPtr(&pa, d)
	putField(h, d)
	putSend(ch, d)
	as := putAppend(nil, d)
	putElem(es, d)
	d[0] = 9
	fmt.Println(m["k"], pa, h.v, <-ch, as[0], es[0], d)

	mm := map[string][2]int{"a": {1, 2}}
	r1 := viaCommaOk(mm, "a")
	r1[0] = 9
	fmt.Println(mm, r1)

	var ia any = [2]int{1, 2}
	r2 := viaAssert[[2]int](ia)
	r2[0] = 9
	r3 := viaAssertOk[[2]int](ia)
	r3[0] = 8
	fmt.Println(ia, r2, r3)

	e := [2]int{1, 2}
	r4 := viaDeref(&e)
	r4[0] = 9
	fmt.Println(e, r4)

	t := [][2]int{{1, 2}, {3, 4}}
	r5 := viaVar(t)
	r5[0] = 9
	r6 := viaVar2(t)
	r6[0] = 8
	r7 := viaRange(t)
	r7[0] = 7
	r8 := viaRangeRet(t)
	r8[0] = 6
	fmt.Println(t, r5, r6, r7, r8)

	r9 := viaSwitch[[2]int](ia)
	r9[0] = 5
	fmt.Println(ia, r9)

	x1, x2 := viaTuple(t)
	x1[0], x2[0] = 9, 9
	r10 := viaReassign(t)
	r10[0] = 8
	r11 := viaIf(t)
	r11[0] = 7
	fmt.Println(t, x1, x2, r10, r11)

	u := [][2]int{{1, 2}}
	fmt.Println(concretePtr(u, &u[0], [2]int{1, 2}), u)
	u = [][2]int{{1, 2}}
	fmt.Println(concreteSlice(u, u[0][:], [2]int{1, 2}), u)
	u = [][2]int{{1, 2}}
	fmt.Println(assertWrite(u, [2]int{1, 2}), u)
	w := [2]int{1, 2}
	fmt.Println(paramConcretePtr(w, &w, [2]int{1, 2}), w)
}
