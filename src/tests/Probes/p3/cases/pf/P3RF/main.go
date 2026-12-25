package main

import (
	"fmt"
	"reflect"

	"P3RF/lib"
)

type localHash lib.Hash

type T struct{}

func (T) Sum(b []byte) [4]byte { return [4]byte{2} }

type I interface{ Sum([]byte) [4]byte }

func g3(a [3]int) ([3]int, [2]int)   { return a, [2]int{} }
func g4(a [4]int) ([4]int, [2]int)   { return a, [2]int{} }
func cb3(cb func([3]int) [2]int)     {}
func cb4(cb func([4]int) [2]int)     {}
func n(a [3]int, b [2]int)           {}

type S struct {
	H  lib.Hash
	T  lib.Twice
	O  lib.Over
	G3 lib.Gen[[3]int]
	G4 lib.Gen[[4]int]
	L  localHash
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	fmt.Println(name, f())
}

func main() {
	var h lib.Hash = lib.Sum
	st := reflect.TypeOf(S{})
	th := reflect.TypeOf(h)
	try("01 field/value", func() any { return st.Field(0).Type == th })
	try("02 nil/value", func() any { return reflect.TypeOf(lib.Hash(nil)) == th })
	try("03 typefor/value", func() any { return reflect.TypeFor[lib.Hash]() == th })
	var i any = h
	try("04 iface/value", func() any { return reflect.TypeOf(i) == th })
	try("05 assert", func() any { _, ok := i.(lib.Hash); return ok })
	tw := lib.Twice(h)
	try("06 twice field/value", func() any { return st.Field(1).Type == reflect.TypeOf(tw) })
	try("07 twice vs hash", func() any { return reflect.TypeOf(tw) == th })
	lh := localHash(h)
	try("08 local field/value", func() any { return st.Field(5).Type == reflect.TypeOf(lh) })
	try("09 local vs hash", func() any { return reflect.TypeOf(lh) == th })
	try("10 local out len", func() any { return st.Field(5).Type.Out(0).Len() })
	var o lib.Over = lib.MakeOver
	try("11 over field/value", func() any { return st.Field(2).Type == reflect.TypeOf(o) })
	try("12 over out/hash", func() any { return reflect.TypeOf(o).Out(0) == th })
	try("13 over field out/hash", func() any { return st.Field(2).Type.Out(0) == th })
	try("14 over() value/hash", func() any { return reflect.TypeOf(o()) == th })
	try("15 over out out len", func() any { return reflect.TypeOf(o).Out(0).Out(0).Len() })
	v3, v4 := lib.Gen[[3]int](g3), lib.Gen[[4]int](g4)
	t3, t4 := reflect.TypeOf(v3), reflect.TypeOf(v4)
	try("16 gen values 3/4", func() any { return t3 == t4 })
	try("17 gen 3 field/value", func() any { return st.Field(3).Type == t3 })
	try("18 gen 4 field/value", func() any { return st.Field(4).Type == t4 })
	try("19 gen fields 3/4", func() any { return st.Field(3).Type == st.Field(4).Type })
	try("20 gen nil 3/4", func() any { return reflect.TypeOf(lib.Gen[[3]int](nil)) == reflect.TypeOf(lib.Gen[[4]int](nil)) })
	try("21 gen typefor 3/value", func() any { return reflect.TypeFor[lib.Gen[[3]int]]() == t3 })
	i3 := lib.Gen[[3]int](lib.Id[[3]int])
	try("22 gen generic value/value", func() any { return reflect.TypeOf(i3) == t3 })
	try("23 gen out lens", func() any { return fmt.Sprint(t3.Out(1).Len(), t4.Out(1).Len(), t3.Out(0).Len(), t4.Out(0).Len()) })
	try("24 gen field out1 len", func() any { return st.Field(3).Type.Out(1).Len() })
	try("25 gen field out0 len", func() any { return st.Field(3).Type.Out(0).Len() })
	made := reflect.MakeFunc(reflect.TypeFor[lib.Hash](), func(a []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf([4]byte{9})}
	})
	try("26 made/typefor", func() any { return made.Type() == reflect.TypeFor[lib.Hash]() })
	try("27 made iface/value", func() any { return reflect.TypeOf(made.Interface()) == th })
	try("28 made call", func() any { return made.Interface().(lib.Hash)(nil) })
	m3 := reflect.MakeFunc(t3, func(a []reflect.Value) []reflect.Value {
		return []reflect.Value{a[0], reflect.ValueOf([2]int{})}
	})
	try("29 made3 type/value", func() any { return m3.Type() == t3 })
	try("30 made3 iface/value", func() any { return reflect.TypeOf(m3.Interface()) == t3 })
	c3, c4 := lib.Cb[[3]int](cb3), lib.Cb[[4]int](cb4)
	try("31 cb 3/4", func() any { return reflect.TypeOf(c3) == reflect.TypeOf(c4) })
	try("32 cb lens", func() any {
		return fmt.Sprint(reflect.TypeOf(c3).In(0).In(0).Len(), reflect.TypeOf(c3).In(0).Out(0).Len(), reflect.TypeOf(c4).In(0).In(0).Len())
	})
	var nv lib.N = n
	try("33 N typefor/value", func() any { return reflect.TypeFor[lib.N]() == reflect.TypeOf(nv) })
	var ng lib.N = lib.Gm[[3]int]
	try("34 N typefor/generic value", func() any { return reflect.TypeFor[lib.N]() == reflect.TypeOf(ng) })
	var r3 lib.R3 = lib.Pair[[3]int]
	try("35 R3 typefor/generic value", func() any { return reflect.TypeFor[lib.R3]() == reflect.TypeOf(r3) })
	try("36 R3 lens", func() any { return fmt.Sprint(reflect.TypeOf(r3).Out(0).Len(), reflect.TypeOf(r3).Out(0).Elem().Len()) })
	var hv lib.Hash = T{}.Sum
	var x I = T{}
	var hi lib.Hash = x.Sum
	try("37 method value", func() any { return reflect.TypeOf(hv) == th })
	try("38 iface method value", func() any { return reflect.TypeOf(hi) == th })
	f := func(b []byte) [4]byte { return [4]byte{3} }
	try("39 converted literal", func() any { return reflect.TypeOf(lib.Hash(f)) == th })
	try("40 reflect convert", func() any { return reflect.ValueOf(f).Convert(reflect.TypeFor[lib.Hash]()).Type() == th })
	try("41 slice elem", func() any { return reflect.TypeOf([]lib.Hash{}).Elem() == th })
	try("42 map elem", func() any { return reflect.TypeOf(map[string]lib.Hash{}).Elem() == th })
	try("43 ptr elem", func() any { return reflect.TypeOf(&h).Elem() == th })
	try("44 chan elem", func() any { return reflect.TypeOf(make(chan lib.Hash)).Elem() == th })
	try("45 names", func() any { return fmt.Sprint(th, reflect.TypeOf(tw), reflect.TypeOf(o), reflect.TypeOf(lh)) })
	try("46 out string", func() any { return fmt.Sprint(th.Out(0), reflect.TypeOf(o).Out(0), st.Field(0).Type.Out(0)) })
	try("47 set field", func() any {
		var s S
		reflect.ValueOf(&s).Elem().Field(0).Set(reflect.ValueOf(h))
		reflect.ValueOf(&s).Elem().Field(3).Set(reflect.ValueOf(v3))
		return s.H != nil && s.G3 != nil
	})
	try("48 over3 elem via Zero", func() any { return reflect.Zero(th.Out(0)).Len() })
}
