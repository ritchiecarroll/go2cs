// Review probe: elements of a type parameter built at their zero, in forms beside the ones the seat names.
package main

import "fmt"

type pairArr[V any] [2]V
type alias2[V any] = [2]V
type box[V any] struct {
	v V
	n int
}

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

func cleared[V any](one V) []V { s := []V{one, one}; clear(s); return s }
func clearedMade[V any](one V) []V {
	s := make([]V, 2)
	s[0], s[1] = one, one
	clear(s)
	return s
}
func grown[V any](one V) []V {
	var s []V
	for i := 0; i < 3; i++ {
		s = append(s, one)
	}
	return s[3:cap(s)]
}
func grownMade[V any](one V) []V {
	s := make([]V, 0)
	for i := 0; i < 3; i++ {
		s = append(s, one)
	}
	return s[3:cap(s)]
}
func namedArr[V any]() pairArr[V]    { var a pairArr[V]; return a }
func aliasArr[V any]() alias2[V]     { var a alias2[V]; return a }
func mapMiss[V any]() [2]V           { m := map[string][2]V{}; return m["x"] }
func mapMissOk[V any]() ([2]V, bool) { m := map[string][2]V{"a": {}}; v, ok := m["x"]; return v, ok }
func chanZero[V any]() [2]V          { c := make(chan [2]V, 1); close(c); return <-c }
func localStruct[V any]() any {
	var s struct {
		a [2]V
		n int
	}
	return s.a
}
func localStructV[V any]() any {
	var s struct {
		v V
		n int
	}
	return s.v
}
func boxed[V any]() []box[V]   { return make([]box[V], 1) }
func boxArr[V any]() [1]box[V] { var a [1]box[V]; return a }
func ptrs[V any]() []*V        { return make([]*V, 2) }
func slices2[V any]() [2][]V   { var a [2][]V; return a }
func Exported[V any]() []V     { return make([]V, 2) }
func made[V any]() []V         { return make([]V, 2) }
func deferred[V any]() (r []V) {
	defer func() { r = make([]V, 1) }()
	return nil
}
func viaGo[V any]() []V {
	c := make(chan []V)
	go func() { c <- make([]V, 1) }()
	return <-c
}
func twoParams[K comparable, V any](k K) map[K][]V { return map[K][]V{k: make([]V, 1)} }
func copied[V any]() []V {
	dst := make([]V, 2)
	copy(dst, make([]V, 1))
	return dst
}
func subArr[V any]() []V { var a [3]V; return a[1:] }
func arrOfArr[V any]() any {
	var a [2][2]V
	b := a
	b[0][0] = a[1][1]
	return b
}
func setThenZero[V any](one V) [2]V {
	a := [2]V{one, one}
	a = [2]V{}
	return a
}

func all[V any](name string, one V) {
	show(name+" 01 clear of a literal slice", func() any { return cleared(one) })
	show(name+" 02 clear of a made slice", func() any { return clearedMade(one) })
	show(name+" 03 spare capacity after append to nil", func() any { return grown(one) })
	show(name+" 04 spare capacity after append to a made slice", func() any { return grownMade(one) })
	show(name+" 05 a named generic array type", func() any { return namedArr[V]() })
	show(name+" 06 a generic alias of an array", func() any { return aliasArr[V]() })
	show(name+" 07 a miss of map[string][2]V", func() any { return mapMiss[V]() })
	show(name+" 08 a comma-ok miss of map[string][2]V", func() any { v, ok := mapMissOk[V](); return fmt.Sprint(v, ok) })
	show(name+" 09 a receive from a closed chan [2]V", func() any { return chanZero[V]() })
	show(name+" 10 a local struct with a [2]V field", func() any { return localStruct[V]() })
	show(name+" 11 a local struct with a V field", func() any { return localStructV[V]() })
	show(name+" 12 make of a generic struct holding V", func() any { return boxed[V]() })
	show(name+" 13 an array of a generic struct holding V", func() any { return boxArr[V]() })
	show(name+" 14 pointers and slices", func() any { return fmt.Sprint(ptrs[V](), slices2[V]()) })
	show(name+" 15 an exported function in main", func() any { return Exported[V]() })
	show(name+" 16 the function as a value", func() any { f := made[V]; g := f; return g() })
	show(name+" 17 in a deferred literal, in a goroutine", func() any { return fmt.Sprint(deferred[V](), viaGo[V]()) })
	show(name+" 18 two type parameters", func() any { return twoParams[string, V]("k") })
	show(name+" 19 copy, a slice of an array", func() any { return fmt.Sprint(copied[V](), subArr[V]()) })
	show(name+" 20 arrays of arrays, assigned from each other", func() any { return arrOfArr[V]() })
	show(name+" 21 a literal, then the empty literal", func() any { return setThenZero(one) })
}

func plain() {
	show("plain 03 spare capacity after append to nil", func() any {
		one := [3]int{1, 2, 3}
		var s [][3]int
		for i := 0; i < 3; i++ {
			s = append(s, one)
		}
		return s[3:cap(s)]
	})
	show("plain 01 clear", func() any {
		one := [3]int{1, 2, 3}
		s := [][3]int{one, one}
		clear(s)
		return s
	})
}

func main() {
	all("[3]int", [3]int{1, 2, 3})
	all("[2][2]int", [2][2]int{{1}, {2}})
	all("int", 7)
	all("string", "s")
	plain()
	f := made[[3]int]
	h := Exported[[2]string]
	fmt.Println(f(), h(), len(made[[5]int]()[1]))
}
