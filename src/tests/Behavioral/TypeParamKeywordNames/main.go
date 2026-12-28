// TypeParamKeywordNames has type parameters named like C# keywords, `func conv[in, out any]`, and like C#'s contextual words and
// golib's own names: functions, types, methods, constraints that name the parameter, closures, local types, embedded generics,
// and the generics of another package.
package main

import (
	"encoding/json"
	"fmt"

	"TypeParamKeywordNames/lib"
)

type own struct {
	in, out int
	event   string
	Object  string `json:"object"`
}

type wrap[in any] struct {
	*lib.Stream[in, string]
	object in
}

func (w wrap[in]) both(more in) (in, []string) {
	object := w.object
	out := w.Push(more).All()
	return object, out
}

type bell struct{}

func (bell) Fire(s string) string { return "ding " + s }

func (o *own) Set(s string) { o.event = s }

func locals(in, out int) (event string) {
	params := in + out
	ref := &params
	*ref++
	func() { event = fmt.Sprint(params) }()
	return
}

func object[object any](v object) object { return v }

func w1[when, where, var_, value any](a when, b where, c var_, d value) (when, where, var_, value) {
	return a, b, c, d
}
func w2[dynamic, notnull, unmanaged, allows any](a dynamic, b notnull, c unmanaged, d allows) (dynamic, notnull, unmanaged, allows) {
	return a, b, c, d
}
func w3[partial, async, yield, get, set any](a partial, b async, c yield, d get, e set) []any {
	return []any{a, b, c, d, e}
}
func w4[global, init_, managed, nameof, await any](a global, b init_, c managed, d nameof, e await) []any {
	return []any{a, b, c, d, e}
}
func w5[slice, array, channel, heap any](a slice, b array, c channel, d heap) ([]slice, map[string]array, chan channel, heap) {
	return []slice{a}, map[string]array{"b": b}, make(chan channel, 1), d
}
func w6[record, union, required, scoped, file any](a record, b union, c required, d scoped, e file) []any {
	return []any{a, b, c, d, e}
}
func w7[System, go_, any_, Func, Action any](a System, b go_, c any_, d Func, e Action) []any {
	return []any{a, b, c, d, e}
}
func w8[field, args, add, remove, and, or, not, with, on, from any](a field, b args, c add, d remove, e and, f or, g not, h with, i on, j from) []any {
	return []any{a, b, c, d, e, f, g, h, i, j}
}
func w9[int, string any](a int, b string) (int, string) { return a, b }

func main() {
	forms()
	containers()

	s := lib.New(func(i int) string { return fmt.Sprint(i * 2) }, 1, 2)
	fmt.Println(s.Push(3).All(), s.Last, s)
	w := wrap[int]{s, 9}
	fmt.Println(w.both(4))
	fmt.Println(lib.Build[own]("x"), lib.Fire(bell{}, "dong"), locals(1, 2), object("o"))
	n := lib.Num[float64]{}
	n.Add(1.5)
	n.Add(2)
	o := own{1, 2, "e", "O"}
	j, err := json.Marshal(o)
	fmt.Printf("%v %+v %#v %s %v %T\n", n, o, o, j, err, w)
	fmt.Println(w1(1, "b", 2.5, 'c'))
	fmt.Println(w2(1, "b", 2.5, 'c'))
	fmt.Println(w3(1, 2, 3, 4, 5), w4(1, 2, 3, 4, 5), w6(1, 2, 3, 4, 5), w7(1, 2, 3, 4, 5), w8(1, 2, 3, 4, 5, 6, 7, 8, 9, 0))
	a, b, c, d := w5(1, 2, 3, 4)
	fmt.Println(a, b, cap(c), d)
	fmt.Println(w9("x", 1))
	words()
}
