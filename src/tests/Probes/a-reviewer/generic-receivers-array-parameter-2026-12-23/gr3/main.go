// Methods of one name on several receivers, with arrays in their signatures: results, parameters, and the parameters of
// a func-typed parameter. What reflect says about each is printed beside the call.
package main

import (
	"fmt"
	"reflect"
)

type one[V any] struct{ v V }
type two[V any] struct{ v V }
type three[V any] struct{ v V }
type plainA struct{ v int }
type plainB struct{ v int }

// generic pointer receivers, a result
func (o *one[V]) res() [2]V { defer nop(); return [2]V{o.v} }
func (t *two[V]) res() [3]V { defer nop(); return [3]V{t.v} }

// generic pointer receivers, an array parameter
func (o *one[V]) par(a [2]V) V { defer nop(); o.v = a[1]; return a[0] }
func (t *two[V]) par(a [3]V) V { defer nop(); t.v = a[2]; return a[0] }

// generic pointer receivers, a func-typed parameter
func (o *one[V]) fun(f func([2]V) int) int { defer nop(); return f([2]V{o.v}) }
func (t *two[V]) fun(f func([3]V) int) int { defer nop(); return f([3]V{t.v}) }

// generic value against generic pointer
func (o three[V]) res() [4]V    { return [4]V{o.v} }
func (o three[V]) par(a [4]V) V { return a[3] }
func (o three[V]) mixed() [2]V  { return [2]V{o.v} }
func (t *two[V]) mixed() [5]V   { defer nop(); return [5]V{t.v} }

// plain value against generic pointer
func (p plainA) res() [6]int      { return [6]int{p.v} }
func (p plainA) par(a [6]int) int { return a[5] }

// two plain types, pointer and value
func (p *plainA) ptr() [7]int      { defer nop(); return [7]int{p.v} }
func (p *plainB) ptr() [8]int      { defer nop(); return [8]int{p.v} }
func (p plainB) res() [9]int       { return [9]int{p.v} }
func (p *plainB) par(a [1]int) int { defer nop(); return a[0] }

// one name, different parameter counts
func (o *one[V]) cnt(a [2]V, n int) [2]V { defer nop(); return a }
func (t *two[V]) cnt(a [3]V) [3]V        { defer nop(); return a }

// a method only one type has
func (o *one[V]) only(f func([2]V)) [2][3]V { defer nop(); f([2]V{o.v}); return [2][3]V{} }

func typ(x any) string { return reflect.TypeOf(x).String() }

func run(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "| panic:", r)
		}
	}()
	fmt.Println(name, "|", f())
}

func main() {
	o, t, th := &one[int]{1}, &two[int]{2}, three[int]{3}
	pa, pb := plainA{4}, plainB{5}
	os, ts := &one[string]{"s"}, &two[string]{"t"}

	run("01 res calls", func() string {
		return fmt.Sprint(o.res(), t.res(), th.res(), pa.res(), pb.res(), os.res(), len(ts.res()))
	})
	run("02 res types", func() string {
		return fmt.Sprint(typ(o.res), typ(t.res), typ(th.res), typ(pa.res), typ(pb.res), typ(os.res))
	})
	run("03 par calls", func() string {
		return fmt.Sprint(o.par([2]int{1, 2}), t.par([3]int{1, 2, 3}), th.par([4]int{3: 9}), pa.par([6]int{5: 8}), pb.par([1]int{7}), o.v, t.v)
	})
	run("04 par types", func() string {
		return fmt.Sprint(typ(o.par), typ(t.par), typ(th.par), typ(pa.par), typ(pb.par))
	})
	run("05 fun calls", func() string {
		return fmt.Sprint(o.fun(func(a [2]int) int { return len(a) + a[0] }), t.fun(func(a [3]int) int { return len(a) + a[0] }))
	})
	run("06 fun types", func() string { return fmt.Sprint(typ(o.fun), typ(t.fun)) })
	run("07 mixed", func() string { return fmt.Sprint(th.mixed(), t.mixed(), typ(th.mixed), typ(t.mixed)) })
	run("08 ptr", func() string { return fmt.Sprint(pa.ptr(), pb.ptr(), typ(pa.ptr), typ(pb.ptr)) })
	run("09 cnt", func() string {
		return fmt.Sprint(o.cnt([2]int{1, 2}, 0), t.cnt([3]int{1}), typ(o.cnt), typ(t.cnt))
	})
	run("10 only", func() string { return fmt.Sprint(o.only(func([2]int) {}), typ(o.only)) })
	run("11 method by name", func() string {
		out := ""
		for _, x := range []any{o, t, th, pa, &pb} {
			rt := reflect.TypeOf(x)
			for i := range rt.NumMethod() {
				out += fmt.Sprint(rt.Method(i).Name, ":", rt.Method(i).Type, " ")
			}
		}
		return out
	})
	run("12 method expressions", func() string {
		return fmt.Sprint(typ((*one[int]).res), typ((*two[int]).par), typ(three[int].res), typ(plainA.res), typ((*plainB).ptr))
	})
	run("13 through an interface", func() string {
		type reser interface{ res() [2]int }
		var r reser = o
		return fmt.Sprint(r.res(), typ(r.res), reflect.ValueOf(r).Type())
	})
	run("14 results read back", func() string {
		r := reflect.TypeOf(t.res)
		p := reflect.TypeOf(t.par)
		f := reflect.TypeOf(t.fun)
		return fmt.Sprint(r.Out(0).Len(), p.In(0).Len(), f.In(0).In(0).Len(), reflect.TypeOf(pb.res).Out(0).Len())
	})
}

func nop() {}
