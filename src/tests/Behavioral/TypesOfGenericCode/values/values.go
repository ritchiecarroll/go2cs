// Package values: a value made in generic code in each operation of reflect.
package values

import (
	"fmt"
	. "reflect"
	"sort"
)

type Any interface{}
type D []Any
type DR []<-chan int
type FD func([]Any, <-chan int) []Any
type S struct {
	L []Any
	C []<-chan int
	M map[string]Any
	F func([]Any) int
	B Box[[]Any]
	A [2]Any
	P *[]Any
}
type Box[T any] struct{ V T }

func toAny[T any](v T) any { return v }
func val[T any](v T) Value { return ValueOf(v) }
func typ[T any](v T) Type  { return TypeOf(v) }
func zero[T any]() Value   { return Zero(TypeOf((*T)(nil)).Elem()) }
func made[T any]() Value   { return New(TypeFor[T]()).Elem() }
func made2[T any]() Value  { return made[T]() }

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	fmt.Println(n, f())
}

// Run runs it.
func Run() {
	ch := make(chan int, 1)
	L, C := []Any{1, "a"}, []<-chan int{ch}
	try("append", func() any { return Append(ValueOf(L), val(L)).Len() })
	try("appendslice", func() any { return AppendSlice(ValueOf(L), val(L)).Len() })
	try("appendslice2", func() any { return AppendSlice(val(L), ValueOf(L)).Len() })
	try("appendslice c", func() any { return AppendSlice(ValueOf(C), val(C)).Len() })
	try("appendslice c2", func() any { return AppendSlice(val(C), ValueOf(C)).Len() })
	try("copy", func() any { return Copy(ValueOf([]Any{0, 0}), val(L)) })
	try("copy c", func() any { return Copy(ValueOf([]<-chan int{nil}), val(C)) })
	try("copy c2", func() any { return Copy(val([]<-chan int{nil}), ValueOf(C)) })
	var s S
	v := ValueOf(&s).Elem()
	try("set L", func() any { v.Field(0).Set(val(L)); return s.L })
	try("set C", func() any { v.Field(1).Set(val(C)); return len(s.C) })
	try("set M", func() any { v.Field(2).Set(val(map[string]Any{"k": 1})); return s.M })
	try("set F", func() any { v.Field(3).Set(val(func(x []Any) int { return len(x) })); return s.F(L) })
	try("set B", func() any { v.Field(4).Set(val(Box[[]Any]{L})); return s.B })
	try("set A", func() any { v.Field(5).Set(val([2]Any{1, 2})); return s.A })
	try("set P", func() any { v.Field(6).Set(val(&L)); return *s.P })
	var d struct {
		D D
		R DR
		F FD
	}
	dv := ValueOf(&d).Elem()
	try("set D", func() any { dv.Field(0).Set(val(L)); return d.D })
	try("set R", func() any { dv.Field(1).Set(val(C)); return len(d.R) })
	try("set FD", func() any { dv.Field(2).Set(val(func(a []Any, c <-chan int) []Any { return a })); return d.F(L, nil) })
	try("set L D", func() any { v.Field(0).Set(val(D(L))); return s.L })
	try("fd", func() any {
		return fmt.Sprint(typ(func(a []Any, c <-chan int) []Any { return a }).AssignableTo(TypeFor[FD]()), typ(FD(nil)) == TypeFor[FD]())
	})
	try("setidx", func() any { v.Field(1).Index(0).Set(val(C).Index(0)); return len(s.C) })
	try("elem set", func() any { val(&s).Elem().Field(0).Set(zero[[]Any]()); return s.L == nil })
	try("made", func() any { m := made[[]Any](); m.Set(val(L)); return m.Len() })
	try("made2", func() any { m := made2[[]Any](); m.Set(ValueOf(L)); return m.Len() })
	try("made2 c", func() any { m := made2[[]<-chan int](); m.Set(ValueOf(C)); return m.Len() })
	mm := map[string][]Any{}
	try("mapset", func() any { ValueOf(mm).SetMapIndex(ValueOf("a"), val(L)); return mm })
	try("mapset2", func() any { val(mm).SetMapIndex(ValueOf("b"), ValueOf(L)); return len(mm) })
	mc := map[string][]<-chan int{}
	try("mapset c", func() any { ValueOf(mc).SetMapIndex(ValueOf("a"), val(C)); return len(mc) })
	f := func(a []Any, b ...Any) string { return fmt.Sprint(len(a), len(b)) }
	try("call", func() any { return ValueOf(f).Call([]Value{val(L), val(1)})[0] })
	try("callslice", func() any { return ValueOf(f).CallSlice([]Value{val(L), val(L)})[0] })
	try("call g", func() any { return val(f).CallSlice([]Value{ValueOf(L), ValueOf(L)})[0] })
	g := func(a []<-chan int, b ...<-chan int) string { return fmt.Sprint(len(a), len(b)) }
	try("callslice c", func() any { return ValueOf(g).CallSlice([]Value{val(C), val(C)})[0] })
	try("call c", func() any { return val(g).Call([]Value{ValueOf(C), ValueOf(C[0])})[0] })
	try("convert", func() any { return val(L).Convert(TypeFor[D]()).Type() })
	try("convert2", func() any { return ValueOf(D(L)).Convert(typ(L)).Len() })
	try("convert c", func() any { return val(C).Convert(TypeFor[DR]()).Type() })
	try("assign D", func() any {
		return fmt.Sprint(typ(L).AssignableTo(TypeFor[D]()), TypeFor[D]().AssignableTo(typ(L)), typ(C).AssignableTo(TypeFor[DR]()), TypeFor[DR]().AssignableTo(typ(C)), typ(Box[[]Any]{}).AssignableTo(TypeFor[Box[[]Any]]()))
	})
	try("conv box", func() any {
		return fmt.Sprint(typ(Box[[]Any]{}).ConvertibleTo(TypeFor[Box[[]Any]]()), val(Box[[]Any]{L}).Convert(TypeFor[Box[[]Any]]()).Field(0).Len())
	})
	try("makeslice", func() any { return MakeSlice(typ(L), 2, 2).Interface().([]Any)[0] == nil })
	try("makemap", func() any { return len(MakeMap(typ(mm)).Interface().(map[string][]Any)) })
	try("makefunc", func() any {
		return MakeFunc(typ(f), func(a []Value) []Value { return []Value{ValueOf("made")} }).Interface().(func([]Any, ...Any) string)(L)
	})
	try("makefunc r", func() any {
		h := func() []Any { return nil }
		return len(MakeFunc(TypeOf(h), func(a []Value) []Value { return []Value{val(L)} }).Interface().(func() []Any)())
	})
	try("send", func() any {
		c := make(chan []Any, 1)
		ValueOf(c).Send(val(L))
		return len(<-c)
	})
	try("deep", func() any {
		return fmt.Sprint(DeepEqual(toAny(L), L), DeepEqual(L, toAny(L)), DeepEqual(toAny(C), C), DeepEqual(S{L: L}, S{L: L}), DeepEqual(any([]any{toAny(L)}), any([]any{L})))
	})
	try("equal", func() any {
		return fmt.Sprint(val([1]Any{1}).Equal(ValueOf([1]Any{1})), toAny([1]Any{1}) == any([1]Any{1}), toAny(&L) == any(&L), val(L).Comparable())
	})
	try("as", func() any {
		_, a := toAny(L).([]Any)
		_, b := toAny(C).([]<-chan int)
		_, c := toAny(mm).(map[string][]Any)
		_, d := toAny(f).(func([]Any, ...Any) string)
		return fmt.Sprint(a, b, c, d)
	})
	try("typeassert", func() any { a, ok := val(L).Interface().([]Any); return fmt.Sprint(len(a), ok) })
	try("seterrs", func() any { x := []any{1}; y := ValueOf(&x).Elem(); y.Set(val([]any{2})); return x })
	try("fields", func() any {
		var n []string
		for i := range TypeOf(s).NumField() {
			n = append(n, fmt.Sprint(TypeOf(s).Field(i).Type == TypeOf(toAny(v.Field(i).Interface())), TypeOf(s).Field(i).Type == TypeOf(v.Field(i).Interface())))
		}
		sort.Strings(n)
		return n
	})
}
