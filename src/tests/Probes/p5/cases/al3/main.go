package main

import (
	"fmt"

	"go2cs/app/in"
	"go2cs/app/params"
	xin "go2cs/app/x/in"
)

var any6 in.Addr6
var table in.Table = in.Table{"a": {1}}
var ptr in.Ptr

type rec struct {
	A  in.Addr
	P  *in.Addr6
	L  in.List
	F  in.Fn
	C  in.Ch
	M  map[in.Addr]in.N
	O  params.Opts
	B  params.BoxInt
	Ar in.Arr
}

type emb struct {
	in.Addr
	in.N
}


func gen[T any](t T) string { return fmt.Sprintf("%T", t) }

func f(a in.Addr, l ...in.Addr) (r in.List, p *in.Addr) {
	r = append(r, a)
	r = append(r, l...)
	return r, &r[0]
}

func kind(v any) string {
	switch x := v.(type) {
	case in.Addr:
		return fmt.Sprint("addr ", x.S)
	case *in.Addr:
		return fmt.Sprint("ptr ", x.S)
	case in.List:
		return fmt.Sprint("list ", len(x))
	case in.Any:
		return fmt.Sprint("any ", x.Twice())
	case in.Fn:
		return fmt.Sprint("fn ", x(in.Addr{4}))
	}
	return "?"
}

func main() {
	any6.Union.A[1] = 7
	r := rec{A: in.Addr{2}, P: &in.Addr6{}, L: in.List{{3}, in.Addr{4}}, F: func(a in.Addr) uint32 { return a.S + 1 }, C: make(in.Ch, 1), M: map[in.Addr]in.N{{5}: 6}, O: params.Opts{{Name: "x"}}, B: params.BoxInt{V: 8}, Ar: in.Arr{1, 2}}
	r.C <- in.Addr{9}
	fmt.Println(r.A, *r.P, r.L, r.F(r.A), <-r.C, r.M[in.Addr{5}], r.O, r.B, r.Ar, len(r.Ar))
	l, p := f(in.Addr{1}, in.Addr{2}, in.Make(3))
	p.S = 10
	fmt.Println(l, in.Sum(l), table["a"].S, ptr == nil)
	ptr = new(in.Addr)
	ptr.S = in.Max
	q := (*in.Addr)(ptr)
	fmt.Println(q.S, kind(*q), kind(q), kind(l), kind(in.N(4)), kind(in.Fn(r.F)), kind(3))
	e := emb{Addr: in.Addr{11}, N: 12}
	fmt.Println(e.S, e.Twice(), e.Addr, struct{ S uint32 }(e.Addr).S)
	fmt.Println(gen(e.Addr), gen(in.Table(nil)), gen(any6), gen(params.Opt{}), gen(xin.Addr{Other: "o"}), xin.Addr{Other: "o"})
	var h in.Holder
	h.A = struct{ S uint32 }{13}
	h.T = make(in.Table)
	h.T["k"] = h.A
	var i any = h.A
	a, ok := i.(in.Addr)
	fmt.Println(h.T, a.S, ok, params.Box[in.Addr]{V: a}.V.S)
	func(x in.Addr) { fmt.Println(x) }(h.A)
}
