package main

import (
	"fmt"
	"slices"
	"sort"
)

var kept []int
var keptAll [][]int
var keptMap = map[string][]int{}
var keptCh = make(chan []int, 1)
var keptAny any
var keptPtr *int

type holder struct{ xs []int }

var keptH holder

func toSort(xs ...int)               { sort.Ints(xs) }
func toGeneric(xs ...int)            { slices.Reverse(xs) }
func toConv(xs ...int)               { ys := []int(xs); ys[0] = 11 }
func toField(xs ...int)              { keptH.xs = xs }
func toChan(xs ...int)               { keptCh <- xs }
func toMap(xs ...int)                { keptMap["k"] = xs }
func toLit(xs ...int)                { keptAll = [][]int{xs} }
func toAppendElem(xs ...int)         { keptAll = append(keptAll[:0], xs) }
func toTuple(xs ...int) (int, []int) { return len(xs), xs }
func toNamed(xs ...int) (r []int)    { r = xs; return }
func toSub(xs ...int)                { kept = xs[1:] }
func toDefer(xs ...int)              { defer func() { xs[0] = 12 }() }
func toRangeWrite(xs ...int) {
	for i := range xs {
		xs[i] = -xs[i]
	}
}
func toClear(xs ...int)       { clear(xs) }
func toAny(xs ...int)         { keptAny = xs }
func toPtr(xs ...int)         { keptPtr = &xs[1] }
func toReassign(xs ...int)    { xs = xs[1:]; xs[0] = 13 }
func toAddrOfSlice(xs ...int) { p := &xs; (*p)[0] = 14 }
func toSwap(xs ...int)        { xs[0], xs[1] = xs[1], xs[0] }
func toIncr(xs ...int)        { xs[0]++; xs[1] += 5 }
func capOf(xs ...int) int     { return cap(xs) }
func isNil(xs ...int) bool    { return xs == nil }
func toLocal(xs ...int)       { ys := xs; ys[2] = 15 }
func toHelper(xs ...int)      { helper(xs) }
func helper(ys []int)         { ys[0] = 16 }
func toKeepHelper(xs ...int)  { keepHelper(xs) }
func keepHelper(ys []int)     { kept = ys }
func toGo(xs ...int) {
	done := make(chan bool)
	go func() { xs[0] = 17; done <- true }()
	<-done
}
func toAppendGrow(xs ...int) []int { return append(xs, 1, 2, 3, 4, 5, 6, 7, 8) }
func toCopyOut(xs ...int) []int    { d := make([]int, len(xs)); copy(d, xs); d[0] = 99; return d }
func toStruct(xs ...int) holder    { return holder{xs} }
func toIfaceArg(xs ...int)         { fmt.Sprint(xs); xs[0] = 18 }

func fresh() []int { return []int{1, 2, 3} }

func main() {
	s := []int{3, 1, 2}
	toSort(s...)
	fmt.Println("sort", s)
	s = fresh()
	toGeneric(s...)
	fmt.Println("generic", s)
	s = fresh()
	toConv(s...)
	fmt.Println("conv", s)
	s = fresh()
	toField(s...)
	keptH.xs[0] = 21
	fmt.Println("field", s)
	s = fresh()
	toChan(s...)
	(<-keptCh)[0] = 22
	fmt.Println("chan", s)
	s = fresh()
	toMap(s...)
	keptMap["k"][0] = 23
	fmt.Println("map", s)
	s = fresh()
	toLit(s...)
	keptAll[0][0] = 24
	fmt.Println("lit", s)
	s = fresh()
	toAppendElem(s...)
	keptAll[0][0] = 25
	fmt.Println("append elem", s)
	s = fresh()
	_, t := toTuple(s...)
	t[0] = 26
	fmt.Println("tuple", s)
	s = fresh()
	toNamed(s...)[0] = 27
	fmt.Println("named result", s)
	s = fresh()
	toSub(s...)
	kept[0] = 28
	fmt.Println("sub", s)
	s = fresh()
	toDefer(s...)
	fmt.Println("defer", s)
	s = fresh()
	toRangeWrite(s...)
	fmt.Println("range write", s)
	s = fresh()
	toClear(s...)
	fmt.Println("clear", s)
	s = fresh()
	toAny(s...)
	keptAny.([]int)[0] = 29
	fmt.Println("any", s)
	s = fresh()
	toPtr(s...)
	*keptPtr = 30
	fmt.Println("ptr", s)
	s = fresh()
	toReassign(s...)
	fmt.Println("reassign", s)
	s = fresh()
	toAddrOfSlice(s...)
	fmt.Println("addr of slice", s)
	s = fresh()
	toSwap(s...)
	fmt.Println("swap", s)
	s = fresh()
	toIncr(s...)
	fmt.Println("incr", s)
	s = make([]int, 2, 7)
	fmt.Println("cap", capOf(s...), capOf(s[:1:4]...), capOf(1, 2, 3), capOf())
	var ns []int
	fmt.Println("nil", isNil(ns...), isNil(s[:0]...), isNil(), isNil([]int{}...), isNil(nil...))
	s = fresh()
	toLocal(s...)
	fmt.Println("local", s)
	s = fresh()
	toHelper(s...)
	fmt.Println("helper", s)
	s = fresh()
	toKeepHelper(s...)
	kept[1] = 31
	fmt.Println("keep helper", s)
	s = fresh()
	toGo(s...)
	fmt.Println("go", s)
	s = fresh()
	g := toAppendGrow(s...)
	g[0] = 32
	fmt.Println("append grow", s, len(g))
	s = fresh()
	c := toCopyOut(s...)
	fmt.Println("copy out", s, c)
	s = fresh()
	h := toStruct(s...)
	h.xs[2] = 33
	fmt.Println("struct", s)
	s = fresh()
	toIfaceArg(s...)
	fmt.Println("iface arg", s)
}
