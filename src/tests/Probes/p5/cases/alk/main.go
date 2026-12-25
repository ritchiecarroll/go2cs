package main

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"

	"alk/lib"
)

type lF = func(int) string
type lS = []string
type lArr = [3]int
type lSt = struct{ A, B int }
type lG[T comparable] = map[T]lib.I
type get struct{ n int }

func (g get) Get() int { return g.n }

type pget struct{ n int }

func (g *pget) Get() int { return g.n }

type sget struct{}

func (sget) Get() string { return "s" }

func k(v any) string {
	switch v := v.(type) {
	case lib.F:
		return "F " + v(1)
	case lib.SF:
		return fmt.Sprint("SF ", v([2]int{1, 2}))
	case lib.S:
		return fmt.Sprint("S ", len(v))
	case lib.M:
		return fmt.Sprint("M ", v["a"])
	case lib.In:
		return fmt.Sprint("In ", cap(v))
	case lib.Out:
		return fmt.Sprint("Out ", cap(v))
	case lib.Arr:
		return fmt.Sprint("Arr ", v)
	case lib.PA:
		v[0] = 9
		return fmt.Sprint("PA ", *v)
	case lib.St:
		return fmt.Sprint("St ", v.A)
	case lib.PS:
		return fmt.Sprint("PS ", v.A)
	case lib.G[int]:
		return fmt.Sprint("G ", v)
	case lib.I:
		return fmt.Sprint("I ", v.Get())
	case lib.Er:
		return "Er " + v.Error()
	case lib.Stringish:
		return "Str " + v.String()
	case lib.U, lib.R:
		return fmt.Sprintf("UR %v", v)
	}
	return fmt.Sprintf("other %T", v)
}

func l(v any) string {
	switch v := v.(type) {
	case lF:
		return "F " + v(1)
	case lS:
		return fmt.Sprint("S ", len(v))
	case lArr:
		return fmt.Sprint("Arr ", v)
	case lSt:
		return fmt.Sprint("St ", v.A)
	case lG[string]:
		return fmt.Sprint("lG ", len(v))
	}
	return fmt.Sprintf("other %T", v)
}

func as(v any) (out string) {
	_, a := v.(lib.F)
	_, b := v.(lib.M)
	_, c := v.(lib.In)
	_, d := v.(lib.Arr)
	_, e := v.(lib.St)
	_, f := v.(lib.Stringish)
	_, g := v.(lib.I)
	_, h := v.(lib.Er)
	_, i := v.(lib.PS)
	_, j := v.(lG[string])
	for _, x := range []bool{a, b, c, d, e, f, g, h, i, j} {
		if x {
			out += "1"
		} else {
			out += "0"
		}
	}
	return out
}

func main() {
	vals := []any{
		func(i int) string { return fmt.Sprint(i) }, func(a [2]int) [3]int { return [3]int{a[0]} }, func(a [3]int) [3]int { return a },
		[]string{"a"}, map[string][2]int{"a": {1, 2}}, map[string][3]int{}, make(chan int), (<-chan int)(make(chan int, 2)), (chan<- int)(make(chan int, 3)),
		[3]int{1}, [2]int{}, &[3]int{4}, &[4]int{}, struct{ A, B int }{5, 6}, &struct{ A int }{7}, struct{}{}, []int{8}, sget{}, get{9}, &get{10}, &pget{11}, pget{12},
		errors.New("e"), time.Second, uint8(3), 'x', int64(5), map[string]lib.I{"q": get{1}}, reflect.TypeOf(0), &sync.Mutex{}, nil,
	}
	for i, v := range vals {
		fmt.Println(i, k(v), "|", l(v), "|", as(v))
	}
	is := []lib.I{get{1}, &pget{2}}
	m := map[lib.I]string{is[0]: "one", is[1]: "two"}
	fmt.Println(m[get{1}], m[is[1]], m[&pget{2}] == "", is[0] == lib.I(get{1}))
	fmt.Printf("%T %T %v\n", is, m, reflect.TypeOf((*lib.I)(nil)).Elem())
	fmt.Println(reflect.TypeOf(get{}).Implements(reflect.TypeFor[lib.I]()), reflect.TypeOf(pget{}).Implements(reflect.TypeFor[lib.I]()))
	var f lib.I = &pget{3}
	switch x := f.(type) {
	case *pget:
		x.n++
	}
	fmt.Println(f.Get())
	switch f.(type) {
	case interface{ Set() }:
		fmt.Println("set")
	case interface{ Get() int }:
		fmt.Println("get")
	}
}
