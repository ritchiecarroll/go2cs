package main

import (
	"fmt"
	"unsafe"
)

type P struct{ n int }

func (p P) String() string { return fmt.Sprint("p", p.n) }

type PP *P
type Q P
type Shower interface{ String() string }

func (p *P) Describe() string {
	p.n++
	if s, ok := any(p).(fmt.Stringer); ok {
		return s.String()
	}
	return "plain"
}

func (p *P) Same(a any) bool { return interface{}(p) == a }

func mixed(v *P) (unsafe.Pointer, *Q, Shower, any, PP, any) {
	v.n++
	return unsafe.Pointer(v), (*Q)(v), Shower(v), any(v), PP(v), interface{}(v)
}

func main() {
	p := &P{1}
	fmt.Println(p.Describe(), p.Same(p), p.Same(&P{2}))
	u, q, s, a, pp, e := mixed(p)
	p.n = 50
	fmt.Println(u == unsafe.Pointer(p), q.n, s.String(), a.(*P).n, (*P)(pp).n, e.(*P) == p)
}
