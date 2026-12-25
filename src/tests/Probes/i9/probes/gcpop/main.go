package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type flat struct{ A, B int }
type mixed struct {
	S string
	N int
}
type eface struct{ typ, data unsafe.Pointer }

type row struct {
	name string
	num  func() uintptr
}

var global int
var globalMixed mixed
var sink [][]byte

func churn() {
	for i := 0; i < 2000; i++ {
		sink = append(sink, make([]byte, 100+i%900))
		if len(sink) > 300 {
			sink = sink[150:]
		}
	}
	runtime.GC()
}

func words(i any) *eface { return (*eface)(unsafe.Pointer(&i)) }

func main() {
	churn()
	pi, ps, pf, pm := new(int), new(string), new(flat), new(mixed)
	*ps, pm.S = "x", "y"
	si, ss, sm := make([]int, 8), make([]string, 8), make([]mixed, 8)
	arr, arrs := new([4]int), new([4]string)
	str := string([]byte("a heap string"))
	m, c, f := map[string]int{"a": 1}, make(chan int), func() int { return *pi }
	var boxedInt, boxedStr, boxedPtr any = 5000, str, pm
	rows := []row{
		{"CONTROL type word of string", func() uintptr { return uintptr(words("").typ) }},
		{"reflect.Type data word of string", func() uintptr { return uintptr(words(reflect.TypeOf("")).data) }},
		{"reflect.ValueOf(reflect.TypeOf).Pointer", func() uintptr { return reflect.ValueOf(reflect.TypeOf("")).Pointer() }},
		{"new(int)", func() uintptr { return uintptr(unsafe.Pointer(pi)) }},
		{"new(string)", func() uintptr { return uintptr(unsafe.Pointer(ps)) }},
		{"new(flat struct)", func() uintptr { return uintptr(unsafe.Pointer(pf)) }},
		{"new(struct with a string)", func() uintptr { return uintptr(unsafe.Pointer(pm)) }},
		{"&flat.B", func() uintptr { return uintptr(unsafe.Pointer(&pf.B)) }},
		{"&mixed.S (string field)", func() uintptr { return uintptr(unsafe.Pointer(&pm.S)) }},
		{"&mixed.N (int field)", func() uintptr { return uintptr(unsafe.Pointer(&pm.N)) }},
		{"&[]int[0]", func() uintptr { return uintptr(unsafe.Pointer(&si[0])) }},
		{"&[]int[3]", func() uintptr { return uintptr(unsafe.Pointer(&si[3])) }},
		{"&[]string[3]", func() uintptr { return uintptr(unsafe.Pointer(&ss[3])) }},
		{"&[]mixed[3]", func() uintptr { return uintptr(unsafe.Pointer(&sm[3])) }},
		{"&[]mixed[3].N", func() uintptr { return uintptr(unsafe.Pointer(&sm[3].N)) }},
		{"unsafe.SliceData([]int)", func() uintptr { return uintptr(unsafe.Pointer(unsafe.SliceData(si))) }},
		{"new([4]int)", func() uintptr { return uintptr(unsafe.Pointer(arr)) }},
		{"&[4]int[2]", func() uintptr { return uintptr(unsafe.Pointer(&arr[2])) }},
		{"new([4]string)", func() uintptr { return uintptr(unsafe.Pointer(arrs)) }},
		{"&[4]string[2]", func() uintptr { return uintptr(unsafe.Pointer(&arrs[2])) }},
		{"unsafe.StringData", func() uintptr { return uintptr(unsafe.Pointer(unsafe.StringData(str))) }},
		{"global int", func() uintptr { return uintptr(unsafe.Pointer(&global)) }},
		{"global struct .N", func() uintptr { return uintptr(unsafe.Pointer(&globalMixed.N)) }},
		{"interface data word: int", func() uintptr { return uintptr(words(boxedInt).data) }},
		{"interface data word: string", func() uintptr { return uintptr(words(boxedStr).data) }},
		{"interface data word: pointer", func() uintptr { return uintptr(words(boxedPtr).data) }},
		{"reflect Pointer: *int", func() uintptr { return reflect.ValueOf(pi).Pointer() }},
		{"reflect Pointer: *mixed", func() uintptr { return reflect.ValueOf(pm).Pointer() }},
		{"reflect Pointer: &mixed.N", func() uintptr { return reflect.ValueOf(&pm.N).Pointer() }},
		{"reflect Pointer: map", func() uintptr { return reflect.ValueOf(m).Pointer() }},
		{"reflect Pointer: chan", func() uintptr { return reflect.ValueOf(c).Pointer() }},
		{"reflect Pointer: func", func() uintptr { return reflect.ValueOf(f).Pointer() }},
		{"reflect Pointer: []int", func() uintptr { return reflect.ValueOf(si).Pointer() }},
		{"reflect Pointer: []string", func() uintptr { return reflect.ValueOf(ss).Pointer() }},
	}
	try := func(r row) (n uintptr, bad string) {
		defer func() {
			if e := recover(); e != nil {
				bad = fmt.Sprint(e)
			}
		}()
		return r.num(), ""
	}
	first := make([]uintptr, len(rows))
	idle := make([]bool, len(rows))
	bad := make([]string, len(rows))
	moved := make([]int, len(rows))
	for i, r := range rows {
		first[i], bad[i] = try(r)
		second, _ := try(r)
		idle[i] = second == first[i]
	}
	last := append([]uintptr{}, first...)
	for round := 0; round < 6; round++ {
		churn()
		for i, r := range rows {
			n, _ := try(r)
			if n != last[i] {
				moved[i]++
			}
			last[i] = n
		}
	}
	for i, r := range rows {
		if len(bad[i]) > 90 {
			bad[i] = bad[i][:90]
		}
		fmt.Printf("%-42s same without GC %-5v changed in %d of 6 GC rounds %s\n", r.name, idle[i], moved[i], bad[i])
	}
	runtime.KeepAlive(sink)
}
