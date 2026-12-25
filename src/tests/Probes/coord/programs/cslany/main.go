package main

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

type MyInt int

func (m MyInt) String() string { return fmt.Sprint("MyInt ", int(m)) }

type MyStr string

func (m MyStr) String() string { return "MyStr " + string(m) }

func (m MyStr) Len() int { return len(m) }

type MyBytes []byte

type MyBool bool

type MyErr struct{ n int }

func (m MyErr) Error() string { return fmt.Sprint("MyErr ", m.n) }

type Pt struct{ X int }

type node struct{ v int }

func (n *node) String() string { return fmt.Sprint("node ", n.v) }

type PNode *node

var n1, n2 = &node{1}, &node{2}

type MyArr [2]int

type MySl []int

type MyMap map[string]int

type MyFn func() int

type number interface {
	~int | ~int64 | ~float64
}

type constraintsSigned interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type Box[T any] struct{ v T }

func (b *Box[T]) Set(v T) { b.v = v }

func (b Box[T]) Get() T { return b.v }

func NewBox[T any](v T) *Box[T] { return &Box[T]{v} }

func id[T any](v T) T { return v }

func swap[A, B any](a A, b B) (B, A) { return b, a }

func count[T any](vs ...T) int { return len(vs) }

func inner[T any](v, w T) any { return []any{any(w), any(v)} }

func apply[T any](v T, f func(T) T) T { return f(v) }

var _ = errors.New

var _ = cmp.Compare[int]

var _ = maps.Keys[map[int]int]

var _ = slices.Clone[[]int]

var _ strings.Builder

var _ time.Duration

func show(label string, v any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "panic", r)
		}
	}()
	switch x := v.(type) {
	case nil:
		fmt.Println(label, "nil")
	case *node:
		fmt.Println(label, "node", x.v)
	case PNode:
		fmt.Println(label, "PNode", x.v)
	case func() int:
		fmt.Println(label, "func", x())
	case MyFn:
		fmt.Println(label, "MyFn", x())
	case chan int:
		fmt.Println(label, "chan", cap(x))
	case []*node, []PNode, [2]*node, [2]PNode, []func() int, []MyFn, [2]func() int, [2]MyFn, []chan int, [2]chan int:
		fmt.Printf("%s %T\n", label, v)
	default:
		fmt.Printf("%s %T %v\n", label, v, v)
	}
}

func run(label string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "panicked:", r)
		}
	}()
	show(label, f())
}

func g_slany_ret[T []any | []int](v, w T) any { return v }
func g_slany_zero[T []any | []int](v, w T) any { var z T; return z }
func g_slany_len[T []any | []int](v, w T) any { return len(v) }
func g_slany_tt[T []any | []int](v, w T) any { return T(v) }
func g_slany_app[T []any | []int](v, w T) any { return append([]T{}, v, w) }
func g_slany_lit[T []any | []int](v, w T) any { return []T{v, w} }
func g_slany_mapv[T []any | []int](v, w T) any { m := map[string]T{"a": v}; m["b"] = w; return m["b"] }
func g_slany_sw[T []any | []int](v, w T) any { switch x := any(v).(type) { case int: return x + 1; case string: return x + "!"; case fmt.Stringer: return x.String(); default: return "other" } }
func g_slany_swt[T []any | []int](v, w T) any { switch any(v).(type) { case T: return "T"; default: return "no" } }
func g_slany_asrt[T []any | []int](v, w T) any { x, ok := any(v).(T); _ = x; return ok }
func g_slany_spr[T []any | []int](v, w T) any { return fmt.Sprint(v, w) }
func g_slany_typ[T []any | []int](v, w T) any { return fmt.Sprintf("%T %v", v, w) }
func g_slany_clos[T []any | []int](v, w T) any { f := func() T { return v }; v = w; return f() }
func g_slany_new[T []any | []int](v, w T) any { p := new(T); *p = v; return *p }
func g_slany_addr[T []any | []int](v, w T) any { p := &v; *p = w; return v }
func g_slany_chan[T []any | []int](v, w T) any { c := make(chan T, 1); c <- v; return <-c }
func g_slany_st[T []any | []int](v, w T) any { s := struct{ f T }{v}; s.f = w; return s.f }
func g_slany_box[T []any | []int](v, w T) any { b := Box[T]{v}; b.Set(w); return b.Get() }
func g_slany_pbox[T []any | []int](v, w T) any { return NewBox(v).Get() }
func g_slany_id[T []any | []int](v, w T) any { return id(v) }
func g_slany_pair[T []any | []int](v, w T) any { a, b := swap(v, w); _ = b; return a }
func g_slany_clear[T []any | []int](v, w T) any { clear(v); return len(v) }
func g_slany_nil[T []any | []int](v, w T) any { if v == nil { return "nil" }; return "set" }
func g_slany_defer[T []any | []int](v, w T) any { r := v; func() { defer func(x T) { r = x }(w) }(); return r }
func g_slany_variad[T []any | []int](v, w T) any { return count(v, w) }
func g_slany_arr[T []any | []int](v, w T) any { a := [2]T{v}; a[1] = w; return a }
func g_slany_nest[T []any | []int](v, w T) any { return inner(v, w) }
func g_slany_fnarg[T []any | []int](v, w T) any { return apply(v, func(x T) T { return x }) }
func g_slany_gochan[T []any | []int](v, w T) any { c := make(chan T); go func(x T) { c <- x }(w); return <-c }
func g_slany_iface[T []any | []int](v, w T) any { var i any = v; return i }

func cg_slany_ret() {
	run("slany/ret/sli", func() any { return g_slany_ret[[]int]([]int{1, 2}, []int{3}) })
	run("slany/ret/sla", func() any { return g_slany_ret[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_zero() {
	run("slany/zero/sli", func() any { return g_slany_zero[[]int]([]int{1, 2}, []int{3}) })
	run("slany/zero/sla", func() any { return g_slany_zero[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_len() {
	run("slany/len/sli", func() any { return g_slany_len[[]int]([]int{1, 2}, []int{3}) })
	run("slany/len/sla", func() any { return g_slany_len[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_tt() {
	run("slany/tt/sli", func() any { return g_slany_tt[[]int]([]int{1, 2}, []int{3}) })
	run("slany/tt/sla", func() any { return g_slany_tt[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_app() {
	run("slany/app/sli", func() any { return g_slany_app[[]int]([]int{1, 2}, []int{3}) })
	run("slany/app/sla", func() any { return g_slany_app[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_lit() {
	run("slany/lit/sli", func() any { return g_slany_lit[[]int]([]int{1, 2}, []int{3}) })
	run("slany/lit/sla", func() any { return g_slany_lit[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_mapv() {
	run("slany/mapv/sli", func() any { return g_slany_mapv[[]int]([]int{1, 2}, []int{3}) })
	run("slany/mapv/sla", func() any { return g_slany_mapv[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_sw() {
	run("slany/sw/sli", func() any { return g_slany_sw[[]int]([]int{1, 2}, []int{3}) })
	run("slany/sw/sla", func() any { return g_slany_sw[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_swt() {
	run("slany/swt/sli", func() any { return g_slany_swt[[]int]([]int{1, 2}, []int{3}) })
	run("slany/swt/sla", func() any { return g_slany_swt[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_asrt() {
	run("slany/asrt/sli", func() any { return g_slany_asrt[[]int]([]int{1, 2}, []int{3}) })
	run("slany/asrt/sla", func() any { return g_slany_asrt[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_spr() {
	run("slany/spr/sli", func() any { return g_slany_spr[[]int]([]int{1, 2}, []int{3}) })
	run("slany/spr/sla", func() any { return g_slany_spr[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_typ() {
	run("slany/typ/sli", func() any { return g_slany_typ[[]int]([]int{1, 2}, []int{3}) })
	run("slany/typ/sla", func() any { return g_slany_typ[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_clos() {
	run("slany/clos/sli", func() any { return g_slany_clos[[]int]([]int{1, 2}, []int{3}) })
	run("slany/clos/sla", func() any { return g_slany_clos[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_new() {
	run("slany/new/sli", func() any { return g_slany_new[[]int]([]int{1, 2}, []int{3}) })
	run("slany/new/sla", func() any { return g_slany_new[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_addr() {
	run("slany/addr/sli", func() any { return g_slany_addr[[]int]([]int{1, 2}, []int{3}) })
	run("slany/addr/sla", func() any { return g_slany_addr[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_chan() {
	run("slany/chan/sli", func() any { return g_slany_chan[[]int]([]int{1, 2}, []int{3}) })
	run("slany/chan/sla", func() any { return g_slany_chan[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_st() {
	run("slany/st/sli", func() any { return g_slany_st[[]int]([]int{1, 2}, []int{3}) })
	run("slany/st/sla", func() any { return g_slany_st[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_box() {
	run("slany/box/sli", func() any { return g_slany_box[[]int]([]int{1, 2}, []int{3}) })
	run("slany/box/sla", func() any { return g_slany_box[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_pbox() {
	run("slany/pbox/sli", func() any { return g_slany_pbox[[]int]([]int{1, 2}, []int{3}) })
	run("slany/pbox/sla", func() any { return g_slany_pbox[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_id() {
	run("slany/id/sli", func() any { return g_slany_id[[]int]([]int{1, 2}, []int{3}) })
	run("slany/id/sla", func() any { return g_slany_id[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_pair() {
	run("slany/pair/sli", func() any { return g_slany_pair[[]int]([]int{1, 2}, []int{3}) })
	run("slany/pair/sla", func() any { return g_slany_pair[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_clear() {
	run("slany/clear/sli", func() any { return g_slany_clear[[]int]([]int{1, 2}, []int{3}) })
	run("slany/clear/sla", func() any { return g_slany_clear[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_nil() {
	run("slany/nil/sli", func() any { return g_slany_nil[[]int]([]int{1, 2}, []int{3}) })
	run("slany/nil/sla", func() any { return g_slany_nil[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_defer() {
	run("slany/defer/sli", func() any { return g_slany_defer[[]int]([]int{1, 2}, []int{3}) })
	run("slany/defer/sla", func() any { return g_slany_defer[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_variad() {
	run("slany/variad/sli", func() any { return g_slany_variad[[]int]([]int{1, 2}, []int{3}) })
	run("slany/variad/sla", func() any { return g_slany_variad[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_arr() {
	run("slany/arr/sli", func() any { return g_slany_arr[[]int]([]int{1, 2}, []int{3}) })
	run("slany/arr/sla", func() any { return g_slany_arr[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_nest() {
	run("slany/nest/sli", func() any { return g_slany_nest[[]int]([]int{1, 2}, []int{3}) })
	run("slany/nest/sla", func() any { return g_slany_nest[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_fnarg() {
	run("slany/fnarg/sli", func() any { return g_slany_fnarg[[]int]([]int{1, 2}, []int{3}) })
	run("slany/fnarg/sla", func() any { return g_slany_fnarg[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_gochan() {
	run("slany/gochan/sli", func() any { return g_slany_gochan[[]int]([]int{1, 2}, []int{3}) })
	run("slany/gochan/sla", func() any { return g_slany_gochan[[]any]([]any{1, "a"}, []any{2}) })
}

func cg_slany_iface() {
	run("slany/iface/sli", func() any { return g_slany_iface[[]int]([]int{1, 2}, []int{3}) })
	run("slany/iface/sla", func() any { return g_slany_iface[[]any]([]any{1, "a"}, []any{2}) })
}

func main() {
	cg_slany_ret()
	cg_slany_zero()
	cg_slany_len()
	cg_slany_tt()
	cg_slany_app()
	cg_slany_lit()
	cg_slany_mapv()
	cg_slany_sw()
	cg_slany_swt()
	cg_slany_asrt()
	cg_slany_spr()
	cg_slany_typ()
	cg_slany_clos()
	cg_slany_new()
	cg_slany_addr()
	cg_slany_chan()
	cg_slany_st()
	cg_slany_box()
	cg_slany_pbox()
	cg_slany_id()
	cg_slany_pair()
	cg_slany_clear()
	cg_slany_nil()
	cg_slany_defer()
	cg_slany_variad()
	cg_slany_arr()
	cg_slany_nest()
	cg_slany_fnarg()
	cg_slany_gochan()
	cg_slany_iface()
}
