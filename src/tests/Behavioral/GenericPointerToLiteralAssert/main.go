// A pointer to an unnamed struct that names a type parameter, made in one generic function and asserted in another: Go has one type
// for the two at the same arguments, whatever each function calls its parameters.
package main

import (
	"fmt"

	"GenericPointerToLiteralAssert/lib"
)

func ask[T any](a any) bool { _, ok := a.(*struct{ X T }); return ok }
func mk[T any](v T) any     { return &struct{ X T }{v} }

func mkOther[E any](v E) any { return &struct{ X E }{v} }

func askTwo[K comparable, V any](a any) string {
	switch p := a.(type) {
	case *struct {
		Key K
		Val V
	}:
		return fmt.Sprint("kv ", p.Key, p.Val)
	case *struct {
		Val V
		Key K
	}:
		return fmt.Sprint("vk ", p.Key, p.Val)
	}
	return "-"
}
func mkTwo[V any, K comparable](k K, v V) any {
	return &struct {
		Key K
		Val V
	}{k, v}
}
func mkSwapped[V any, K comparable](k K, v V) any {
	return &struct {
		Val V
		Key K
	}{v, k}
}

type num interface{ ~int | ~float64 }

func askNum[N num](a any) (sum N) {
	if p, ok := a.(*struct{ S []N }); ok {
		for _, x := range p.S {
			sum += x
		}
		p.S = append(p.S, sum)
	}
	return sum
}
func mkNum[N num](x ...N) any { return &struct{ S []N }{x} }

func askArr[T any](a any) (T, bool) {
	p, ok := a.(*struct{ A [2]T })
	if !ok {
		var z T
		return z, false
	}
	p.A[1] = p.A[0]
	q := *p
	q.A[0] = q.A[1]
	return p.A[1], true
}
func mkArr[T any](x T) any { return &struct{ A [2]T }{[2]T{x}} }

type box[T any] struct{ v T }

func (b box[T]) ask(a any) bool { _, ok := a.(*struct{ B box[T] }); return ok }
func (b *box[E]) mk() any       { return &struct{ B box[E] }{*b} }

func askVal[T any](a any) bool { _, ok := a.(struct{ X T }); return ok }
func mkVal[T any](v T) any     { return struct{ X T }{v} }

func one[T any](v T) bool {
	var a any = &struct{ Q T }{v}
	_, ok := a.(*struct{ Q T })
	return ok
}

// The struct holds another unnamed struct, and the value of the inner one is written out, comes from a variable, or is set later.
func nested[T any](v T) (any, bool) {
	var a any = &struct{ In struct{ Y T } }{struct{ Y T }{v}}
	p, ok := a.(*struct{ In struct{ Y T } })
	return p.In.Y, ok
}
func mkNested[T any](v T) any { return &struct{ In struct{ Y T } }{struct{ Y T }{v}} }
func askNested[E any](a any) (y E, ok bool) {
	p, ok := a.(*struct{ In struct{ Y E } })
	if ok {
		y, p.In.Y = p.In.Y, y
	}
	return y, ok
}
func mkRows[T any](v T) any {
	row := struct{ Y T }{v}
	out := &struct{ Rows []struct{ Y T } }{[]struct{ Y T }{{v}, {Y: v}}}
	out.Rows = append(out.Rows, row)
	return out
}
func askRows[E any](a any) int {
	if p, ok := a.(*struct{ Rows []struct{ Y E } }); ok {
		return len(p.Rows)
	}
	return -1
}
func mkDeep[K comparable, T any](k K, v T) any {
	d := &struct {
		N struct{ C int }
		M map[K]*struct{ Z struct{ Q T } }
	}{N: struct{ C int }{7}}
	d.M = map[K]*struct{ Z struct{ Q T } }{k: {struct{ Q T }{v}}}
	return d
}
func askDeep[V any, K comparable](a any, k K) any {
	switch d := a.(type) {
	case *struct {
		N struct{ C int }
		M map[K]*struct{ Z struct{ Q V } }
	}:
		return fmt.Sprint(d.N.C, d.M[k].Z.Q)
	}
	return nil
}

func main() {
	fmt.Println(ask[int](mk(1)), ask[string](mk(1)), ask[string](mkOther("s")), ask[[]int](mk([]int{1})), ask[any](mk[any](nil)))
	fmt.Println(askTwo[string, int](mkTwo("k", 1)), askTwo[string, int](mkSwapped("k", 2)), askTwo[int, string](mkTwo("k", 1)), askTwo[int, int](mkTwo(1, 2)))
	n := mkNum(1.5, 2)
	fmt.Println(askNum[float64](n), askNum[float64](n), askNum[int](n))
	fmt.Println(askArr[int](mkArr(4)))
	fmt.Println(askArr[string](mkArr(4)))
	b := box[int]{3}
	fmt.Println(b.ask(b.mk()), box[string]{}.ask(b.mk()))
	fmt.Println(askVal[int](mkVal(1)), askVal[int](mk(1)), one(1), one("s"))
	fmt.Println(lib.Ask[int](lib.Make(6)))
	fmt.Println(lib.Ask[float64](lib.Make(6)))
	e := mkEarlier([]string{"a", "b", "c"})
	fmt.Println(askEarlier[string](e), askEarlier[string](e), askEarlier[int](e))
	fmt.Println(nested(3))
	i := mkNested(1)
	fmt.Println(askNested[int](i))
	fmt.Println(askNested[int](i))
	fmt.Println(askNested[string](i))
	fmt.Println(askRows[int](mkRows(1)), askRows[string](mkRows(1)))
	fmt.Println(askDeep[string](mkDeep(1, "q"), 1), askDeep[int](mkDeep(1, "q"), 1), askDeep[string](mkDeep("1", "q"), 1))
	p := mk(5)
	m := map[any]int{p: 1}
	fmt.Println(m[p], p == p, p == mk(5))
}
