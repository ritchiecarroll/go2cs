package main

import (
	"fmt"
	"reflect"
	"runtime"
	"sort"
	"unsafe"
)

type unsafeIntf struct {
	typ unsafe.Pointer
	ptr unsafe.Pointer
}

func rt2id(rt reflect.Type) uintptr { return uintptr(((*unsafeIntf)(unsafe.Pointer(&rt))).ptr) }

type ent struct {
	rtid uintptr
	rt   reflect.Type
	fe   func(*int) string
}
type ents [56]ent
type arr [56]uintptr

var junk [][]byte

var (
	avArr arr
	av    = avArr[:]
)

func search(s []uintptr, v uintptr) (i uint, ok bool) {
	var h uint
	var j uint = uint(len(s))
LOOP:
	if i < j {
		h = (i + j) >> 1
		if s[h] < v {
			i = h + 1
		} else {
			j = h
		}
		goto LOOP
	}
	return i, i < uint(len(s)) && s[i] == v
}

func list(pass int) *ents {
	var i uint = 0
	var s ents
	fn := func(v interface{}) {
		xrt := reflect.TypeOf(v)
		if pass == 0 {
			av[i] = rt2id(xrt)
		}
		n := xrt.String()
		s[i] = ent{rt2id(xrt), xrt, func(*int) string { return n }}
		i++
	}
	fn([]interface{}(nil))
	fn([]string(nil))
	fn([][]byte(nil))
	fn([]float32(nil))
	fn([]float64(nil))
	fn([]uint8(nil))
	fn([]uint64(nil))
	fn([]int(nil))
	fn([]int32(nil))
	fn([]int64(nil))
	fn([]bool(nil))
	fn(map[string]interface{}(nil))
	fn(map[string]string(nil))
	fn(map[string][]byte(nil))
	fn(map[string]uint8(nil))
	fn(map[string]uint64(nil))
	fn(map[string]int(nil))
	fn(map[string]int32(nil))
	fn(map[string]float64(nil))
	fn(map[string]bool(nil))
	fn(map[uint8]interface{}(nil))
	fn(map[uint8]string(nil))
	fn(map[uint8][]byte(nil))
	fn(map[uint8]uint8(nil))
	fn(map[uint8]uint64(nil))
	fn(map[uint8]int(nil))
	fn(map[uint8]int32(nil))
	fn(map[uint8]float64(nil))
	fn(map[uint8]bool(nil))
	fn(map[uint64]interface{}(nil))
	fn(map[uint64]string(nil))
	fn(map[uint64][]byte(nil))
	fn(map[uint64]uint8(nil))
	fn(map[uint64]uint64(nil))
	fn(map[uint64]int(nil))
	fn(map[uint64]int32(nil))
	fn(map[uint64]float64(nil))
	fn(map[uint64]bool(nil))
	fn(map[int]interface{}(nil))
	fn(map[int]string(nil))
	fn(map[int][]byte(nil))
	fn(map[int]uint8(nil))
	fn(map[int]uint64(nil))
	fn(map[int]int(nil))
	fn(map[int]int32(nil))
	fn(map[int]float64(nil))
	fn(map[int]bool(nil))
	fn(map[int32]interface{}(nil))
	fn(map[int32]string(nil))
	fn(map[int32][]byte(nil))
	fn(map[int32]uint8(nil))
	fn(map[int32]uint64(nil))
	fn(map[int32]int(nil))
	fn(map[int32]int32(nil))
	fn(map[int32]float64(nil))
	fn(map[int32]bool(nil))
	if pass == 0 {
		sort.Slice(av, func(i, j int) bool { return av[i] < av[j] })
	}
	sort.Slice(s[:], func(i, j int) bool { return s[i].rtid < s[j].rtid })
	return &s
}

func main() {
	a := list(0)
	for p := 1; p < 4; p++ {
		junk = nil
		for q := 0; q < 200000; q++ {
			junk = append(junk, make([]byte, 40))
		}
		runtime.GC()
		b := list(p)
		for i := range b {
			e := &b[i]
			if e.rtid != a[i].rtid || e.rt != a[i].rt || e.fe(nil) != e.rt.String() || av[i] != e.rtid || rt2id(e.rt) != e.rtid {
				fmt.Println(p, i, e.rt, a[i].rt, e.fe(nil), av[i] == e.rtid, rt2id(e.rt) == e.rtid)
			}
			if i > 0 && b[i-1].rtid >= e.rtid {
				fmt.Println("order", i, b[i-1].rt, e.rt)
			}
			k, ok := search(av, rt2id(e.rt))
			if !ok || b[k].rt != e.rt {
				fmt.Println("search", i, k, ok, e.rt)
			}
		}
	}
	fmt.Println("done", len(av))
}
