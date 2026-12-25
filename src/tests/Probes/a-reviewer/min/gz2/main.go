package main

import "fmt"

type A3 [3]int

type S struct {
	a [2]int
	n int
}

func makeLen[V any]() []V         { return make([]V, 2) }
func makeCap[V any]() []V         { return make([]V, 2, 4) }
func makeCapFull[V any]() []V     { return make([]V, 1, 3)[:3] }
func makeZeroLen[V any]() []V     { return make([]V, 0, 2)[:2] }
func varArr[V any]() (a [2]V)     { return }
func litArr[V any]() [2]V         { return [2]V{} }
func litArrOne[V any](one V) [2]V { return [...]V{1: one} }
func newArr[V any]() *[2]V        { return new([2]V) }
func sliceOfArr[V any]() [][2]V   { return make([][2]V, 1) }
func sliceLit[V any](one V) []V   { return []V{2: one} }
func mapOfSlice[V any]() []V      { m := map[string][]V{"k": make([]V, 1)}; return m["k"] }
func nested[V any]() [2][2]V      { var a [2][2]V; return a }
func localVar[V any]() V          { var a [2]V; return a[1] }
func elemAddr[V any]() *V         { xs := make([]V, 2, 4); return &xs[1] }
func elemAddrArr[V any]() *V      { var a [2]V; return &a[1] }
func grown[V any](one V) []V      { xs := make([]V, 1, 1); xs = append(xs, one); return xs[:cap(xs)][:2] }
func structOf[V any]() struct{ xs [2]V } {
	var s struct{ xs [2]V }
	return s
}
func viaRange[V any]() (out []V) {
	for _, v := range [2]V{} {
		out = append(out, v)
	}
	for _, v := range make([]V, 1, 2) {
		out = append(out, v)
	}
	return
}

func line(name, label string, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "|", label, "| PANIC", e)
		}
	}()
	fmt.Println(name, "|", label, "|", f())
}

func all[V any](name string, one V) {
	line(name, "make len", func() string { return fmt.Sprint(makeLen[V]()) })
	line(name, "make len cap", func() string { return fmt.Sprint(makeCap[V]()) })
	line(name, "make cap resliced", func() string { return fmt.Sprint(makeCapFull[V](), makeZeroLen[V]()) })
	line(name, "var [2]V", func() string { return fmt.Sprint(varArr[V]()) })
	line(name, "[2]V{}", func() string { return fmt.Sprint(litArr[V]()) })
	line(name, "[...]V{1: one}", func() string { return fmt.Sprint(litArrOne(one)) })
	line(name, "new([2]V)", func() string { return fmt.Sprint(*newArr[V]()) })
	line(name, "make([][2]V, 1)", func() string { return fmt.Sprint(sliceOfArr[V]()) })
	line(name, "[]V{2: one}", func() string { return fmt.Sprint(sliceLit(one)) })
	line(name, "map of slices", func() string { return fmt.Sprint(mapOfSlice[V]()) })
	line(name, "[2][2]V", func() string { return fmt.Sprint(nested[V]()) })
	line(name, "element of var [2]V", func() string { return fmt.Sprint(localVar[V]()) })
	line(name, "&make(len,cap)[1]", func() string { return fmt.Sprint(*elemAddr[V]()) })
	line(name, "&var [2]V [1]", func() string { return fmt.Sprint(*elemAddrArr[V]()) })
	line(name, "append then reslice", func() string { return fmt.Sprint(grown(one)) })
	line(name, "struct{ xs [2]V }", func() string { return fmt.Sprint(structOf[V]()) })
	line(name, "range", func() string { return fmt.Sprint(viaRange[V]()) })
}

func main() {
	all("[3]int", [3]int{1, 2, 3})
	all("A3", A3{1, 2, 3})
	all("S", S{a: [2]int{1, 2}, n: 3})
	all("[2]S", [2]S{{a: [2]int{1, 2}, n: 3}})
	all("[2][2]int", [2][2]int{{1, 2}, {3, 4}})
	all("[1]string", [1]string{"s"})
	all("int", 5)
}
