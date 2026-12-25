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
	_, _, _, _, _, _ = m, c, f, boxedInt, boxedStr, boxedPtr
	held := func(name string, p unsafe.Pointer) row { return row{"held " + name, func() uintptr { return uintptr(p) }} }
	rows := []row{
		held("type word of string", words("").typ),
		held("reflect.Type data word", words(reflect.TypeOf("")).data),
		held("new(int)", unsafe.Pointer(pi)),
		held("&flat.B", unsafe.Pointer(&pf.B)),
		held("&mixed.N", unsafe.Pointer(&pm.N)),
		held("&[]int[0]", unsafe.Pointer(&si[0])),
		held("&[]string[3]", unsafe.Pointer(&ss[3])),
		held("&[]mixed[3].N", unsafe.Pointer(&sm[3].N)),
		held("&[4]int[2]", unsafe.Pointer(&arr[2])),
		held("unsafe.StringData", unsafe.Pointer(unsafe.StringData(str))),
		held("global struct .N", unsafe.Pointer(&globalMixed.N)),
		held("interface data word: int", words(boxedInt).data),
	}
	typed := &sm[3].N
	rows = append(rows, row{"held typed *int &[]mixed[3].N", func() uintptr { return uintptr(unsafe.Pointer(typed)) }})
	typedS := &si[0]
	rows = append(rows, row{"held typed *int &[]int[0]", func() uintptr { return uintptr(unsafe.Pointer(typedS)) }})
	rows = append(rows, row{"fresh &[]int[0] while one is held", func() uintptr { return uintptr(unsafe.Pointer(&si[0])) }})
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
	_, _ = arrs, ps
	runtime.KeepAlive(sink)
}
