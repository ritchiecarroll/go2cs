// Review probe: the forms P3E1 found unsized, in functions that carry the companion for another reason.
package main

import "fmt"

type pairArr[V any] [2]V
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

func namedArr[V any]() pairArr[V] { _ = make([]V, 0); var a pairArr[V]; return a }
func mapMiss[V any]() [2]V        { _ = make([]V, 0); m := map[string][2]V{}; return m["x"] }
func chanZero[V any]() [2]V       { _ = make([]V, 0); c := make(chan [2]V, 1); close(c); return <-c }
func boxed[V any]() []box[V]      { _ = make([]V, 0); return make([]box[V], 1) }
func boxArr[V any]() [1]box[V]    { _ = make([]V, 0); var a [1]box[V]; return a }
func mapOfSlices[V any]() any {
	m := map[string][][2]V{}
	m["k"] = append(m["k"], [2]V{})
	return m["k"]
}
func rangeArr[V any]() (n int) {
	var a [2][2]V
	for _, row := range a {
		for range row {
			n++
		}
	}
	return
}
func chanSent[V any](one V) [2]V { c := make(chan [2]V, 1); c <- [2]V{one}; return <-c }

func all[V any](name string, one V) {
	show(name+" 05 a named generic array type", func() any { return namedArr[V]() })
	show(name+" 07 a miss of map[string][2]V", func() any { return mapMiss[V]() })
	show(name+" 09 a receive from a closed chan [2]V", func() any { return chanZero[V]() })
	show(name+" 12 make of a generic struct holding V", func() any { return boxed[V]() })
	show(name+" 13 an array of a generic struct holding V", func() any { return boxArr[V]() })
	show(name+" 25 a map of slices of [2]V", func() any { return mapOfSlices[V]() })
	show(name+" 26 a range over [2][2]V", func() any { return rangeArr[V]() })
	show(name+" 27 a chan [2]V, one element sent", func() any { return chanSent(one) })
}

func main() {
	all("[3]int", [3]int{1, 2, 3})
	all("int", 7)
}
