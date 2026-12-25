package main

import (
	"fmt"
	"unsafe"

	"sr5/lib"
)

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			fmt.Println(n, "panic", s[:min(len(s), 100)])
		}
	}()
	fmt.Println(n, f())
}

type PT *int
type UP unsafe.Pointer
type one struct{ p *int }
type withPT struct { a PT; b int }
type withIP struct { a *int; b int }
type withUP struct { a UP; b int }
type withE struct { one; b int }
type sPT struct { b int; a PT }
type sIP struct { b int; a *int }

func (v *withIP) get() int { return v.b }
func rd(v *withIP) int     { return *v.a }

type pv struct{ n int }

func (v pv) String() string { return fmt.Sprint("pv", v.n) }

type pp struct{ n int }

func (v *pp) String() string { return fmt.Sprint("pp", v.n) }

func Show[T any, PT interface { *T; fmt.Stringer }](v T) string { return lib.Describe(PT(&v)) }

func aL() any { x, ok := lib.One().(struct{ L []struct{ N int } }); return fmt.Sprint(x, ok) }
func main() {
	n := 7
	try("PT a", func() any { w := withPT{&n, 5}; v := (*withIP)(unsafe.Pointer(&w)); return *v.a })
	try("PT b", func() any { w := withPT{&n, 5}; v := (*withIP)(unsafe.Pointer(&w)); return v.b })
	try("PT set", func() any { m := 9; w := withPT{&n, 5}; v := (*withIP)(unsafe.Pointer(&w)); v.a = &m; return *w.a })
	try("PT one", func() any { w := withPT{&n, 5}; return *(*withIP)(unsafe.Pointer(&w)).a })
	try("PT meth", func() any { w := withPT{&n, 5}; return (*withIP)(unsafe.Pointer(&w)).get() })
	try("PT fn", func() any { w := withPT{&n, 5}; return rd((*withIP)(unsafe.Pointer(&w))) })
	try("IP a", func() any { w := withIP{&n, 5}; v := (*withPT)(unsafe.Pointer(&w)); return *v.a })
	try("IP whole", func() any { w := withIP{&n, 5}; v := (*withPT)(unsafe.Pointer(&w)); return (*v).b })
	try("IP copy", func() any { w := withIP{&n, 5}; v := *(*withPT)(unsafe.Pointer(&w)); return v.b })
	try("sl a", func() any { w := []withPT{{&n, 5}}; v := (*withIP)(unsafe.Pointer(&w[0])); return *v.a })
	try("UP a", func() any { w := withUP{UP(&n), 5}; v := (*withIP)(unsafe.Pointer(&w)); return *v.a })
	try("E a", func() any { w := withE{one{&n}, 5}; v := (*withIP)(unsafe.Pointer(&w)); return *v.a })
	try("same place", func() any { w := struct{ a, b PT }{&n, &n}; v := (*struct{ a, b *int })(unsafe.Pointer(&w)); return *v.b })
	try("after a", func() any { w := sPT{5, &n}; v := (*sIP)(unsafe.Pointer(&w)); return *v.a })
	try("after all", func() any { w := sPT{5, &n}; v := *(*sIP)(unsafe.Pointer(&w)); return *v.a })
	p := new(withPT)
	*p = withPT{&n, 6}
	try("ptr a", func() any { v := (*withIP)(unsafe.Pointer(p)); return *v.a })
	fmt.Println(Show(pv{1}), Show(pp{2}), lib.Describe(&pp{3}))
	try("anon One", aL)
	try("anon Two", func() any { x, ok := lib.Two().(struct{ P *struct{ N int } }); return fmt.Sprint(x.P.N, ok) })
	try("anon Nil", func() any { x, ok := lib.Nil().(struct{ P *struct{ N int } }); return fmt.Sprint(x.P, ok) })
	try("anon If", func() any { x, ok := lib.If().(struct{ F []interface{ M() } }); return fmt.Sprint(x, ok) })
}
