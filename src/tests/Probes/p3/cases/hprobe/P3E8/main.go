// Review probe: functions that read a map whose value is an array of the type parameter, and how they are reached.
package main

import "fmt"

type tbl[V any] map[string][2]V

type holder[V any] struct {
	m map[string][2]V
}

type pt struct {
	x, y int
}

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

func miss[V any]() [2]V { m := map[string][2]V{}; return m["x"] }

func hit[V any](one V) [2]V { m := map[string][2]V{"x": {one}}; return m["x"] }

func commaOk[V any]() ([2]V, bool) { m := map[string][2]V{}; v, ok := m["x"]; return v, ok }

func named[V any]() [2]V { m := tbl[V]{}; return m["x"] }

func field[V any]() [2]V { h := holder[V]{m: map[string][2]V{}}; return h.m["x"] }

func nested[V any]() [2][2]V { m := map[int][2][2]V{}; return m[1] }

func inner[V any]() [2]V { m := map[string]map[int][2]V{"a": {}}; return m["a"][1] }

func elemRead[V any]() V { m := map[string][2]V{}; return m["x"][1] }

func lenOf[V any]() int { m := map[string][2]V{}; return len(m["x"]) }

func storeOnly[V any](one V) int { m := map[string][2]V{}; m["x"] = [2]V{one}; return len(m) }

func ranged[V any](one V) (out [][2]V) {
	m := map[string][2]V{"x": {one}}
	for _, v := range m {
		out = append(out, v)
	}
	return
}

func viaParam[V any](m map[string][2]V) [2]V { return m["x"] }

func viaConstraint[M ~map[string][2]V, V any](m M) [2]V { return m["x"] }

func through[V any]() [2]V { return miss[V]() }

func Exported[V any]() [2]V { return miss[V]() }

func rec[V any](n int) [2]V {
	if n > 0 {
		return rec[V](n - 1)
	}
	m := map[int][2]V{}
	return m[n]
}

func (h holder[V]) get() [2]V { return h.m["x"] }

func all[V any](name string, one V) {
	show(name+" 01 miss", func() any { return miss[V]() })
	show(name+" 02 hit", func() any { return hit(one) })
	show(name+" 03 comma ok", func() any { v, ok := commaOk[V](); return fmt.Sprint(v, ok) })
	show(name+" 04 named map type", func() any { return named[V]() })
	show(name+" 05 map in a field", func() any { return field[V]() })
	show(name+" 06 value [2][2]V", func() any { return nested[V]() })
	show(name+" 07 map of maps", func() any { return inner[V]() })
	show(name+" 08 element of a miss", func() any { return elemRead[V]() })
	show(name+" 09 len of a miss", func() any { return lenOf[V]() })
	show(name+" 10 store only", func() any { return storeOnly(one) })
	show(name+" 11 range", func() any { return ranged(one) })
	show(name+" 12 map from the caller", func() any { return viaParam(map[string][2]V{}) })
	show(name+" 13 map by constraint", func() any { return viaConstraint(tbl[V]{}) })
	show(name+" 14 through another generic", func() any { return through[V]() })
	show(name+" 15 exported caller", func() any { return Exported[V]() })
	show(name+" 16 recursive", func() any { return rec[V](2) })
	show(name+" 17 method (Known issues: length 0)", func() any { return holder[V]{m: map[string][2]V{}}.get() })
	f := miss[V]
	show(name+" 18 as a value", func() any { return f() })
}

func main() {
	all("[3]int", [3]int{1, 2, 3})
	all("int", 7)
	all("string", "s")
	all("pt", pt{1, 2})
	all("[]int", []int{1})
	g := miss[[2][2]int]
	fmt.Println("value of an instance:", g(), len(miss[[4]byte]()[1]))
}
