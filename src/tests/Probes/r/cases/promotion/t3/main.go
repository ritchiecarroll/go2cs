package main

import (
	"fmt"

	"t3/lib"
)

type kinder interface{ Kind() string }

type my int64

func set[N int64 | float64](dest *lib.Agg, n N) { *dest = lib.Hist[N]{Count: n} }

func ret[N lib.Num](n N) lib.Agg { return lib.Sum[N]{Points: []lib.Point[N]{{n}, {n + 1}}, Mono: true} }

func ptr[N any](n N) lib.Agg { return &lib.Ptr[N]{V: n} }

func pair[K comparable, V any](k K, v V) lib.Agg { return lib.Pair[K, V]{k, v} }

func swapped[K, V comparable](k K, v V) lib.Agg { return lib.Pair[V, K]{v, k} }

func half[V any](v V) lib.Agg { return lib.Pair[string, V]{"k", v} }

func nested[N any](n N) lib.Agg { return lib.Pair[int, []N]{1, []N{n}} }

func deeper[N any](n N) lib.Agg { return lib.Pair[string, lib.Point[N]]{"d", lib.Point[N]{n}} }

func stringer[N lib.Num](n N) fmt.Stringer { return lib.Hist[N]{n} }

func local[N lib.Num](n N) kinder { return lib.Hist[N]{n} }

func asAny[N lib.Num](n N) any { return lib.Hist[N]{n} }

func marked[N lib.Num](n N) lib.Mark { return lib.Hist[N]{n} }

func typed[N any](n N) lib.Typed[N] { return lib.Point[N]{n} }

type agg[N lib.Num] struct{ n N }

func (a *agg[N]) metric() lib.Metric {
	return lib.Metric{Name: "m", Data: lib.Sum[N]{Points: []lib.Point[N]{{a.n}}}, M: lib.Sum[N]{}}
}

func (a agg[N]) all() []lib.Agg { return []lib.Agg{lib.Hist[N]{a.n}, lib.Sum[N]{}, &lib.Hist[N]{a.n}} }

func arg[N lib.Num](n N) string { return kind(lib.Hist[N]{n}) }

func kind(a lib.Agg) string { return a.Kind() }

func closure[N lib.Num](n N) func() lib.Agg {
	return func() lib.Agg { return lib.Hist[N]{n} }
}

func inMap[N lib.Num](n N) map[string]lib.Agg { return map[string]lib.Agg{"a": lib.Hist[N]{n}} }

func sw[N lib.Num](a lib.Agg) string {
	switch v := a.(type) {
	case lib.Hist[N]:
		return fmt.Sprint("hist of N ", v.Count)
	case *lib.Hist[N]:
		return "pointer"
	}
	return "other"
}

func main() {
	var a lib.Agg
	set(&a, int64(3))
	fmt.Println(a.Kind(), a == lib.Agg(lib.Hist[int64]{3}))
	fmt.Println(lib.IsHist(a))
	set(&a, 2.5)
	fmt.Println(a.Kind(), a.(lib.Hist[float64]).Count)
	fmt.Println(lib.IsHist(a))
	fmt.Printf("%T %v\n", a, a)
	fmt.Println(ret(int64(1)).Kind(), ret(0.5).Kind(), ret(my(4)).Kind())
	fmt.Println(ptr("s").Kind(), ptr([]int{1}).Kind())
	fmt.Println(pair("k", 1.5).Kind(), swapped(1, "v").Kind(), half(true).Kind(), nested(uint8(3)).Kind(), deeper("p").Kind())
	fmt.Println(stringer(int64(7)), stringer(7.5).String(), local(my(2)).Kind())
	fmt.Println(asAny(int64(9)), asAny(9.5).(fmt.Stringer).String(), marked(1.5) != nil)
	fmt.Println(typed("t").Val(), typed(4).Val())
	m := (&agg[float64]{0.25}).metric()
	fmt.Println(m.Data.Kind(), m.M != nil)
	for _, x := range (agg[int64]{5}).all() {
		fmt.Print(x.Kind(), " ", sw[int64](x), " ", sw[float64](x), "; ")
	}
	fmt.Println()
	fmt.Println(arg(int64(1)), closure(6.5)().Kind(), inMap(my(8))["a"].Kind())
	_, ok := pair("k", 1).(lib.Pair[string, int])
	_, no := pair("k", 1).(lib.Pair[int, string])
	fmt.Println(ok, no)
}
