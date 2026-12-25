package main

import (
	"fmt"
	"sync"
	"unsafe"
)

func main() { fixed(); more() }

type In struct{ A, B, C int }

type Wr struct {
	tag string
	In  In
}

type T3 struct{ a, b, c int }

type SA struct {
	arr [3]int
	n   int
}

func line(label string, xs ...any) { fmt.Println(append([]any{"fixed", label}, xs...)...) }

func keys(xs ...any) int {
	m := map[any]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return len(m)
}

func smFound(k, q any) bool {
	var sm sync.Map
	sm.Store(k, 1)
	_, ok := sm.Load(q)
	return ok
}

func fixed() {
	// 1. two lengths over one place are two types: unequal as interfaces, two keys
	s := []int{1, 2, 3, 4}
	line("len 2 vs 4", any((*[2]int)(s)) == any((*[4]int)(s)), keys((*[2]int)(s), (*[4]int)(s)), smFound((*[2]int)(s), (*[4]int)(s)))
	line("len 2 vs 2", (*[2]int)(s) == (*[2]int)(s[:2]), any((*[2]int)(s)) == any((*[2]int)(s[:3])), keys((*[2]int)(s), (*[2]int)(s[:2])), smFound((*[2]int)(s), (*[2]int)(s[:2])))
	line("len 2 moved", (*[2]int)(s) == (*[2]int)(s[1:]), keys((*[2]int)(s), (*[2]int)(s[1:])), (*[2]int)(s[2:]) == (*[2]int)(s[2:4]), keys((*[2]int)(s[2:]), (*[2]int)(s[2:4])))
	a := [4]int{1, 2, 3, 4}
	line("unsafe 2 vs slice 2", (*[2]int)(unsafe.Pointer(&a)) == (*[2]int)(a[:2]), keys((*[2]int)(unsafe.Pointer(&a)), (*[2]int)(a[:2])), smFound((*[2]int)(unsafe.Pointer(&a)), (*[2]int)(a[:2])))
	line("unsafe 2 vs whole 4", any((*[2]int)(unsafe.Pointer(&a))) == any(&a), keys((*[2]int)(unsafe.Pointer(&a)), &a), keys((*[4]int)(unsafe.Pointer(&a)), &a), (*[4]int)(unsafe.Pointer(&a)) == &a)
	line("unsafe 2 vs unsafe 4", any((*[2]int)(unsafe.Pointer(&a))) == any((*[4]int)(unsafe.Pointer(&a))), keys((*[2]int)(unsafe.Pointer(&a)), (*[4]int)(unsafe.Pointer(&a))), keys((*[2]int)(unsafe.Pointer(&a[0])), (*[3]int)(unsafe.Pointer(&a[0]))))
	line("tail 2", (*[2]int)(unsafe.Pointer(&a[2])) == (*[2]int)(a[2:]), keys((*[2]int)(unsafe.Pointer(&a[2])), (*[2]int)(a[2:]), (*[2]int)(a[2:4])), (*[2]int)(unsafe.Pointer(&a[1])) == (*[2]int)(a[2:]))

	// 3. a store through a shorter view keeps the rest
	p2 := (*[2]int)(unsafe.Pointer(&a))
	*p2 = [2]int{9, 8}
	line("store through [2]int view", a, *p2)
	p2[1] = 7
	*p2 = [2]int{}
	line("zero through [2]int view", a, *p2)
	copy(p2[:], []int{5, 6, 7})
	line("after copy", a)
	sv := []int{1, 2, 3, 4}
	ps := (*[2]int)(sv[1:])
	*ps = [2]int{9, 8}
	pm := (*[3]int)(unsafe.Pointer(&sv[1]))
	pm[2] = 7
	line("view over a slice", sv, *ps, *pm, ps == (*[2]int)(unsafe.Pointer(pm)), keys(ps, (*[2]int)(unsafe.Pointer(pm))))

	// 4. a slice over neighbouring fields and the field itself
	w := &Wr{In: In{1, 2, 3}}
	fs := unsafe.Slice(&w.In.A, 3)
	line("field slice", &fs[1] == &w.In.B, &fs[0] == &w.In.A, &fs[2] == &w.In.C, keys(&fs[1], &w.In.B), keys(&fs[0], &w.In.A, &fs[2], &w.In.C), smFound(&fs[1], &w.In.B), &fs[1] == &w.In.C)
	fs[1] = 20
	*(&fs[2]) = 30
	line("field slice writes", w.In, fs)

	// 5a. a moved pointer, by the forms unsafe allows (arithmetic and conversion in one expression)
	b := [4]int{1, 2, 3, 4}
	m1 := (*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + 2*unsafe.Sizeof(b[0])))
	m2 := (*int)(unsafe.Add(unsafe.Pointer(&b[3]), -8))
	m3 := (*int)(unsafe.Add(unsafe.Pointer(&b), 16))
	line("moved", m1 == &b[2], m2 == &b[2], m3 == &b[2], m1 == m2, keys(m1, m2, m3, &b[2]), smFound(m1, &b[2]), smFound(&b[2], m2), smFound(m3, m1), *m1, *m2, *m3)
	mp := map[*int]string{&b[2]: "direct"}
	mp[m1] += "+uintptr"
	mp[m2] += "+add"
	mp[m3] += "+base"
	line("moved as key", len(mp), mp[&b[2]])
	var st SA
	e1 := (*int)(unsafe.Add(unsafe.Pointer(&st), 8))
	e2 := (*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&st.arr[0])) + 8))
	line("moved in a struct", e1 == &st.arr[1], e2 == &st.arr[1], e1 == e2, keys(e1, e2, &st.arr[1]), smFound(e1, e2))
	n1 := (*int)(unsafe.Add(unsafe.Pointer(&st), unsafe.Offsetof(st.n)))
	line("moved to a field", n1 == &st.n, keys(n1, &st.n), smFound(n1, &st.n))

	// 5b. one address, two static types, compared as unsafe.Pointer
	line("array and first element", unsafe.Pointer(&b) == unsafe.Pointer(&b[0]), unsafe.Pointer(&st.arr) == unsafe.Pointer(&st.arr[0]), unsafe.Pointer(&st) == unsafe.Pointer(&st.arr),
		unsafe.Pointer(&st) == unsafe.Pointer(&st.arr[0]), unsafe.Pointer(w) == unsafe.Pointer(&w.tag), unsafe.Pointer(&w.In) == unsafe.Pointer(&w.In.A))
	line("array and first element keys", keys(unsafe.Pointer(&b), unsafe.Pointer(&b[0])), keys(unsafe.Pointer(&st.arr), unsafe.Pointer(&st.arr[0])), keys(unsafe.Pointer(&st), unsafe.Pointer(&st.arr)),
		keys(unsafe.Pointer(&w.In), unsafe.Pointer(&w.In.A)), uintptr(unsafe.Pointer(&b)) == uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&st.arr)) == uintptr(unsafe.Pointer(&st.arr[0])))
	line("not the same address", unsafe.Pointer(&b) == unsafe.Pointer(&b[1]), unsafe.Pointer(&st.arr) == unsafe.Pointer(&st.n), keys(unsafe.Pointer(&b[0]), unsafe.Pointer(&b[1])))
}

type Inner struct {
	tag string
	arr [3]int
}

func ukeys(xs ...unsafe.Pointer) int {
	m := map[unsafe.Pointer]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return len(m)
}

// more: the same element reached two ways, compared typed, as unsafe.Pointer and as a map[unsafe.Pointer] key
func more() {
	a := [3]int{1, 2, 3}
	e1 := &a[1]
	m1 := (*int)(unsafe.Add(unsafe.Pointer(&a), 8))
	m0 := (*int)(unsafe.Add(unsafe.Pointer(&a[0]), 8))
	line("local element: base+8 vs &a[1]", e1 == m1, unsafe.Pointer(e1) == unsafe.Pointer(m1), ukeys(unsafe.Pointer(e1), unsafe.Pointer(m1)), unsafe.Pointer(&a[1]) == unsafe.Add(unsafe.Pointer(&a), 8))
	line("local element: elem0+8 vs &a[1]", e1 == m0, unsafe.Pointer(e1) == unsafe.Pointer(m0), ukeys(unsafe.Pointer(e1), unsafe.Pointer(m0)), unsafe.Pointer(&a[1]) == unsafe.Add(unsafe.Pointer(&a[0]), 8))
	in := &Inner{arr: [3]int{1, 2, 3}}
	pa := &in.arr
	ps := (*[3]int)(in.arr[:])
	p0 := (*[3]int)(unsafe.Pointer(&in.arr[0]))
	line("field array: &f vs from slice", pa == ps, unsafe.Pointer(pa) == unsafe.Pointer(ps), ukeys(unsafe.Pointer(pa), unsafe.Pointer(ps)))
	line("field array: &f vs from &f[0]", pa == p0, unsafe.Pointer(pa) == unsafe.Pointer(p0), ukeys(unsafe.Pointer(pa), unsafe.Pointer(p0)), unsafe.Pointer(&in.arr) == unsafe.Pointer(&in.arr[0]))
	xs := [][3]int{{1, 2, 3}}
	qa := &xs[0]
	qs := (*[3]int)(xs[0][:])
	line("slice element array: &x vs from slice", qa == qs, unsafe.Pointer(qa) == unsafe.Pointer(qs), ukeys(unsafe.Pointer(qa), unsafe.Pointer(qs)), unsafe.Pointer(&xs[0]) == unsafe.Pointer(&xs[0][0]))
	// the visited-set idiom: a pointer and the same place again, keyed as unsafe.Pointer
	seen := map[unsafe.Pointer]bool{unsafe.Pointer(&in.arr): true}
	line("visited set", seen[unsafe.Pointer(&in.arr)], seen[unsafe.Pointer(pa)], seen[unsafe.Pointer(ps)], seen[unsafe.Pointer(&in.arr[0])], seen[unsafe.Pointer(&in.arr[1])])
	var sm sync.Map
	sm.Store(unsafe.Pointer(pa), 1)
	_, f1 := sm.Load(unsafe.Pointer(ps))
	_, f2 := sm.Load(unsafe.Pointer(&in.arr))
	line("sync.Map of unsafe.Pointer", f1, f2)
	line("as interfaces", any(unsafe.Pointer(pa)) == any(unsafe.Pointer(ps)), any(unsafe.Pointer(e1)) == any(unsafe.Pointer(m1)), any(pa) == any(ps), any(e1) == any(m1))
	line("ordered", uintptr(unsafe.Pointer(pa)) == uintptr(unsafe.Pointer(ps)), uintptr(unsafe.Pointer(e1)) == uintptr(unsafe.Pointer(m1)), uintptr(unsafe.Pointer(&a[2]))-uintptr(unsafe.Pointer(&a[0])))
}
