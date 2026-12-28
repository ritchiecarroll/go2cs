package main

import (
	"fmt"
	"sync"
	"unsafe"
)

type mac [6]byte

func (m mac) String() string { return fmt.Sprintf("%x:%x", m[0], m[5]) }
func (m *mac) Bump() *mac    { m[5]++; return m }

type key [4]uint32

func (k key) Sum() (s uint32) {
	for _, x := range k {
		s += x
	}
	return
}
func (k *key) Mix(o key) {
	for i := range k {
		k[i] ^= o[i]
	}
}

type frame struct {
	To, From mac
	Kind     uint16
	Pad      [2]byte
	K        key
}

var global frame

type holder struct {
	f  frame
	fs []frame
	p  *frame
	m  map[string]frame
}

func ret() frame         { return frame{To: mac{1, 5: 2}, K: key{1, 2, 3, 4}} }
func (f *frame) swap()   { f.To, f.From = f.From, f.To; f.To.Bump() }
func (f frame) val() mac { f.To.Bump(); return f.To }

func two() (mac, error) { return mac{7}, nil }

func frames() {
	b := make([]byte, 32)
	for i := range b {
		b[i] = byte(i + 1)
	}
	f := (*frame)(unsafe.Pointer(&b[0]))
	f.swap()
	fmt.Println(f.To, f.From, f.val(), f.To, f.K.Sum())
	l := *f
	l.To.Bump().Bump()
	l.K.Mix(f.K)
	fmt.Println(l.To, f.To, l.K, l.K.Sum())
	global = *f
	global.From.Bump()
	global.K.Mix(key{1, 1, 1, 1})
	fmt.Println(global.From, global.K.Sum() == f.K.Sum())
	h := holder{f: *f, fs: make([]frame, 2), p: f, m: map[string]frame{"a": l}}
	h.f.To.Bump()
	h.fs[1].To.Bump()
	h.fs[1].From = h.f.To
	h.p.To.Bump()
	x := h.m["a"]
	fmt.Println(h.f.To, h.fs[1].To, h.fs[1].From, b[5], h.m["a"].To, h.m["a"].K.Sum() == x.K.Sum(), ret().To, ret().K.Sum())
	arr := [2]frame{ret(), {From: x.To}}
	arr[0].To.Bump()
	i := 1
	arr[i].From.Bump()
	for _, a := range arr {
		a.To.Bump()
		fmt.Print(a.To, a.From, " ")
	}
	fmt.Println(arr[0].To, arr[1].From)
	var t mac
	t, _ = two()
	f.From = t
	m, err := two()
	f.To = m
	fmt.Println(f.From, f.To, err)
	ch := make(chan mac, 2)
	ch <- f.To
	ch <- l.To
	f.To = <-ch
	f.To[5] = 200
	l.From = <-ch
	fmt.Println(f.To, l.From, any(l.From) == any(l.To))
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := *f
			for range 100 {
				c.To.Bump()
			}
			if g == 0 {
				global.To = c.To
			}
		}()
	}
	wg.Wait()
	fmt.Println(global.To, f.To)
	func() {
		p := &l.From
		q := &f.From
		*p, *q = *q, *p
		p.Bump()
		fmt.Println(l.From, *q, p == &l.From, *p == l.From)
	}()
	z := frame{}
	fmt.Println(z.To == mac{}, z == frame{}, z.K, len(z.K), cap(z.To), unsafe.Sizeof(z.To), unsafe.Offsetof(z.K))
	pk := &f.K[2]
	*pk = 9
	pf := &f.From[1]
	*pf = 8
	fmt.Println(b[24:28], f.From, f.K)
	tt := []struct {
		m mac
		k *key
	}{{f.To, &f.K}, {m: ret().To}}
	tt[0].k[0] = 0
	fmt.Println(tt[0].m, f.K.Sum(), tt[1].m)
	if s, ok := any(f.To).(interface{ String() string }); ok {
		fmt.Println(s.String())
	}
	if _, ok := any(&f.To).(interface{ Bump() *mac }); ok {
		fmt.Println("bump")
	}
}
