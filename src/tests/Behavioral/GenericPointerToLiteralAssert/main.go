// A pointer to an unnamed struct that names a type parameter, made in one generic function and asserted in another: Go has one type
// for the two at the same arguments, whatever each function calls its parameters.
package main

import "fmt"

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

type arr interface{ ~[2]int | ~[3]int }

func askCore[A arr](a any) (n int) {
	p, ok := a.(*struct{ C A })
	if !ok {
		return -1
	}
	c := *p
	c.C[0] = 9
	return p.C[0]
}
func mkCore[A any](v A) any { return &struct{ C A }{v} }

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
	fmt.Println(askCore[[2]int](mkCore([2]int{1, 2})))
	e := mkEarlier([]string{"a", "b", "c"})
	fmt.Println(askEarlier[string](e), askEarlier[string](e), askEarlier[int](e))
	p := mk(5)
	m := map[any]int{p: 1}
	fmt.Println(m[p], p == p, p == mk(5))
}
