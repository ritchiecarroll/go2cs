package main

import (
	"fmt"
	"reflect"
	"sync/atomic"
	"unsafe"
)

type up = unsafe.Pointer

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	f()
}

type eface struct{ rtype, data unsafe.Pointer }
type Point struct{ A, B int }
type FPair struct{ X, Y float64 }
type Vec struct{ X, Y int }
type PT *int
type withPT struct {
	a PT
	b int
}
type withIP struct {
	a *int
	b int
}
type two1 struct{ a, b PT }
type two2 struct{ a, b *int }

func (w *withIP) getB() int { return w.b }

type SA struct {
	F int
	N string
}
type SB struct {
	F int
	N string
}
type K3 struct{ K [3]byte }
type K4 struct{ K [4]byte }
type G[T any] struct {
	K T
	N string
}
type Str string
type Strs []Str
type A3 [3]byte
type holds struct {
	p *int
	k int
}
type stp struct{ p *int }
type pair struct{ a, b int }
type Named struct{ S string }

func main() {
	n := 5
	pn := &n
	try("eface-field", func() {
		var i any = 1
		var j any = 2
		s := *(*eface)(up(&j))
		e := (*eface)(up(&i))
		e.rtype = s.rtype
		e.data = s.data
		fmt.Println("eface-field", i)
	})
	try("eface-whole", func() {
		var i any = 1
		var j any = "x"
		*(*eface)(up(&i)) = *(*eface)(up(&j))
		fmt.Println("eface-whole", i)
	})
	try("eface-data", func() {
		var i any = 1234
		a, b := (*eface)(up(&i)).data, (*eface)(up(&i)).data
		fmt.Println("eface-data", a == b, *(*int)(a))
	})
	try("eface-map", func() {
		m := map[string]int{"a": 1}
		var i any = m
		p := (*eface)(up(&i)).data
		fmt.Println("eface-map", p == *(*up)(up(&m)))
		fmt.Println((*(*map[string]int)(up(&p)))["a"])
	})
	try("newat", func() {
		f := 1.5
		fmt.Println("newat", reflect.NewAt(reflect.TypeFor[uint64](), up(&f)).Elem().Uint())
	})
	try("newat-str", func() {
		s := "a"
		reflect.NewAt(reflect.TypeFor[int](), up(&s)).Elem().Int()
		fmt.Println("newat-str ok")
	})
	try("newat-b", func() {
		b := []byte{1, 2, 3, 4, 5, 6}
		fmt.Println("newat-b", reflect.NewAt(reflect.TypeFor[uint32](), up(&b[1])).Elem().Uint())
	})
	try("newat-uptr", func() {
		x := 77
		p := up(uintptr(up(&x)))
		fmt.Println("newat-uptr", reflect.NewAt(reflect.TypeFor[int](), p).Elem().Int(), reflect.NewAt(reflect.TypeFor[uint64](), p).Elem().Uint())
	})
	try("first", func() {
		p := &Point{1, 2}
		q := (*FPair)(up(&p.A))
		q.Y = 1
		fmt.Println("first", p.B, q == (*FPair)(up(p)), any(q) == reflect.NewAt(reflect.TypeFor[FPair](), up(&p.A)).Interface())
		v := (*Vec)(up(&p.A))
		fmt.Println("vec", v == (*Vec)(up(p)), v.X)
	})
	try("view", func() {
		w := withPT{pn, 2}
		v := (*withIP)(up(&w))
		v.b = 6
		fmt.Println("view", v.b, w.b, *(&v.b), (*withIP)(up(&w)).b)
		fmt.Println("view.a", *v.a)
	})
	try("viewwhole", func() { w := withPT{pn, 2}; v := (*withIP)(up(&w)); fmt.Println("viewwhole", (*v).b, *(*v).a); x := *v; fmt.Println(x.b) })
	try("viewmeth", func() { w := withPT{pn, 2}; v := (*withIP)(up(&w)); fmt.Println("viewmeth", v.getB()) })
	try("view2", func() { w := two1{pn, pn}; v := (*two2)(up(&w)); fmt.Println("view2", *v.a, *v.b) })
	try("arrpt", func() { w := [2]PT{pn, pn}; v := (*[2]*int)(up(&w)); fmt.Println("arrpt", *v[1]) })
	try("slot-struct", func() {
		v := struct{ p, q *int }{p: pn}
		fmt.Println("slot-struct", (*int)(atomic.LoadPointer((*up)(up(&v)))) == pn)
	})
	try("slot-write", func() {
		var p *int
		*(*up)(up(&p)) = up(pn)
		fmt.Println("slot-write", p == pn)
		m1, m2 := map[int]int{1: 1}, map[int]int{2: 2}
		*(*up)(up(&m1)) = *(*up)(up(&m2))
		fmt.Println(m1)
	})
	try("slot-var", func() { var p *int; a := (*up)(up(&p)); *a = up(pn); fmt.Println("slot-var", p == pn) })
	try("slot-fn", func() { var p *int; func(a *up) { *a = up(pn) }((*up)(up(&p))); fmt.Println("slot-fn", p == pn) })
	try("slot-fv", func() { var p *int; f := atomic.StorePointer; f((*up)(up(&p)), up(pn)); fmt.Println("slot-fv", p == pn) })
	try("arr0", func() {
		var arr [3]int
		fmt.Println("arr0", &arr[0] == (*int)(up(&arr)), up(&arr[0]) == up(&arr))
		pa := &arr
		fmt.Println(&arr[0] == &pa[0])
		*(*int)(up(&arr)) = 4
		fmt.Println(arr)
	})
	try("typedstore", func() { var u up; *(**int)(up(&u)) = pn; fmt.Println("typedstore", u == up(pn)) })
	try("slptr", func() { as := []*SA{{1, "a"}}; bs := *(*[]*SB)(up(&as)); fmt.Println("slptr", bs[0].N) })
	try("mapv", func() { as := map[string]SA{"a": {1, "a"}}; bs := *(*map[string]SB)(up(&as)); fmt.Println("mapv", bs["a"].N) })
	try("slstruct", func() { as := []SA{{1, "a"}}; bs := *(*[]SB)(up(&as)); bs[0].F = 9; fmt.Println("slstruct", bs[0].N, as) })
	try("k3k4", func() { k := &[2]K3{{[3]byte{1, 2, 3}}, {}}; v := (*K4)(up(&k[0])); fmt.Println("k3k4", len(v.K[:])) })
	try("k3k4i", func() { k := &[2]K3{{[3]byte{1, 2, 3}}, {}}; v := (*K4)(up(&k[0])); i := 1; fmt.Println("k3k4i", v.K[i]) })
	try("arrarr", func() { k := [3][2]byte{{1, 2}, {3, 4}, {5, 6}}; v := (*[2][3]byte)(up(&k)); fmt.Println("arrarr", v[0]) })
	try("i8u8", func() { k := struct{ K [3]int8 }{[3]int8{-1, 2, 3}}; v := (*struct{ K [3]uint8 })(up(&k)); fmt.Println("i8u8", v.K) })
	try("refnum", func() {
		k := []struct {
			M map[string]int
			N int32
		}{{nil, 3}}
		v := *(*[]struct {
			M map[string]int
			N uint32
		})(up(&k))
		fmt.Println("refnum", v[0].N)
	})
	try("slarr", func() { k := [][4]byte{{1, 2, 3, 4}}; v := *(*[]K4)(up(&k)); fmt.Println("slarr", v[0].K) })
	try("slarr2", func() { k := [][2]int32{{1, 2}}; v := *(*[][2]uint32)(up(&k)); fmt.Println("slarr2", v[0]) })
	try("defsl", func() { k := []string{"a"}; v := *(*Strs)(up(&k)); fmt.Println("defsl", v[0]) })
	try("size", func() { k := []int64{1, 2}; v := *(*[]int32)(up(&k)); fmt.Println("size", v[0]) })
	try("a3", func() {
		k := struct {
			K A3
			N string
		}{A3{1, 2, 3}, "x"}
		v := (*struct {
			K [3]byte
			N string
		})(up(&k))
		fmt.Println("a3", v.K[0])
	})
	try("glen", func() { g := G[[3]byte]{K: [3]byte{1, 2, 3}}; v := (*G[[4]byte])(up(&g)); fmt.Println("glen", len(v.K[:])) })
	try("arrptr", func() {
		k := uint64(0x0807060504030201)
		b := unsafe.Slice((*byte)(up(&k)), 8)
		fmt.Println("arrptr", b[:4:4], [4]byte(b))
		p := (*[4]byte)(up(&b[2]))
		fmt.Println(p[:])
		try("arrptr-i", func() { fmt.Println("arrptr-i", p[0]) })
		q := (*[4]byte)(b)
		fmt.Println(q[1])
	})
	try("us-row", func() { var m [3][2]int32; fmt.Println("us-row", len(unsafe.Slice(&m[0][0], 6))) })
	try("us-ref", func() { x := pn; s := unsafe.Slice(&x, 1); fmt.Println("us-ref", *s[0]) })
	try("us-reff", func() { st := stp{pn}; s := unsafe.Slice(&st.p, 1); fmt.Println("us-reff", *s[0]) })
	try("us-arr", func() { var a [2]int; s := unsafe.Slice(&a, 1); fmt.Println("us-arr", s) })
	try("us-hold", func() { h := holds{pn, 1}; s := unsafe.Slice(&h.k, 1); fmt.Println("us-hold", s) })
	try("us-holds", func() { h := []holds{{pn, 1}, {pn, 2}}; s := unsafe.Slice(&h[1].k, 1); s[0] = 4; fmt.Println("us-holds", h[1].k) })
	try("us-ok", func() {
		s := []*int{pn}
		t := unsafe.Slice(&s[0], 1)
		t[0] = nil
		ss := []string{"a"}
		nn := unsafe.Slice((*Named)(up(&ss[0])), 1)
		nn[0].S = "b"
		k := 3
		ks := unsafe.Slice(&k, 1)
		ks[0] = 8
		st := pair{1, 2}
		bs := unsafe.Slice(&st.b, 1)
		bs[0] = 7
		arr := [3]int8{1, 2, 3}
		ab := unsafe.Slice((*byte)(up(&arr)), len(arr))
		ab[1] = 9
		fmt.Println("us-ok", s, ss, k, st, arr, &ks[0] == &k, unsafe.SliceData(bs) == &st.b)
	})
	try("sameview", func() {
		p := &struct{ A, B int }{1, 2}
		ar := (*[2]int)(up(&p.A))
		ar[1] = 5
		fmt.Println("sameview", *ar, p.B, ar == (*[2]int)(up(p)), &ar[1] == &p.B)
	})
	try("sameview-ref", func() {
		s := &struct {
			A, B int
			Name string
		}{1, 2, "x"}
		ar := (*[2]int)(up(&s.A))
		fmt.Println("sameview-ref", ar[1])
	})
	try("fieldarith", func() {
		p := struct{ x, y int64 }{1, 2}
		q := (*int64)(unsafe.Add(up(&p), 8))
		fmt.Println("fieldarith", *q, q == &p.y)
	})
	try("overlay", func() {
		b := make([]byte, 16)
		u := unsafe.Slice((*uint64)(up(&b[0])), 2)
		u[0] = 0x01020304
		fmt.Println("overlay", b[:4])
		b[8] = 7
		fmt.Println(u[1])
	})
	try("pun", func() { b := []byte("abc"); s := *(*string)(up(&b)); fmt.Println("pun", s, len(s)); b[0] = 'z'; fmt.Println(s) })
	try("strstore", func() { b := []byte("abc"); *(*string)(up(&b)) = "zz"; fmt.Println("strstore", len(b)) })
	try("strstorev", func() { b := []byte("abc"); p := (*string)(up(&b)); *p = "zz"; fmt.Println("strstorev", len(b)) })
	try("func", func() {
		var f func() int
		g := func() int { return n }
		*(*up)(up(&f)) = *(*up)(up(&g))
		fmt.Println("func", f())
	})
}
