// Guards two shapes github.com/google/btree v1.1.3 reaches (client-go's closure), with btree's own names:
//
//   - a value of a GENERIC named func type (LessFunc[T]) passed to a STRUCTURAL func parameter that names the
//     caller's own type parameter (items[T].find's `less func(T, T) bool`), as btree's node[T] methods pass
//     n.cow.less;
//   - a DEFINED type over a named func type: btree's `type ItemIterator ItemIteratorG[Item]`, over an instantiated
//     generic one, and the same shape over a same-package named func type (Twice), a generic one (Visit[T]) and
//     another package's (Stop, over context.CancelFunc). Go converts between each and its base explicitly, and a
//     func literal is assignable to each.
//
// Beside them: the B1 call made inside a func literal in the generic method, and from a method whose receiver renames
// the type parameter; another package consuming btree's iterator (iterlib); and a method on a defined-over-func type,
// called directly and through an interface it satisfies.
package main

import (
	"context"
	"fmt"

	"GenericNamedFuncArg/iterlib"
)

// LessFunc and ItemIteratorG have btree's shapes.
type LessFunc[T any] func(a, b T) bool

type ItemIteratorG[T any] func(item T) bool

type items[T any] []T

// find takes the order as a structural func parameter, as btree's items[T].find does.
func (s items[T]) find(item T, less func(T, T) bool) (int, bool) {
	for i, x := range s {
		if !less(x, item) {
			return i, !less(item, x)
		}
	}

	return len(s), false
}

type tree[T any] struct {
	less  LessFunc[T]
	items items[T]
}

// insert passes the named LessFunc[T] field to the structural parameter.
func (t *tree[T]) insert(v T) bool {
	i, found := t.items.find(v, t.less)

	if found {
		return false
	}

	t.items = append(t.items, v)
	copy(t.items[i+1:], t.items[i:])
	t.items[i] = v

	return true
}

// count makes the same call inside a func literal, where the innermost function is the literal and not the method
// that declares T.
func (t *tree[T]) count(vs []T) int {
	n := 0

	forEach(vs, func(v T) {
		if _, found := t.items.find(v, t.less); found {
			n++
		}
	})

	return n
}

// has names the receiver's type parameter U, so the wrap names U as well.
func (t *tree[U]) has(v U) bool {
	_, found := t.items.find(v, t.less)
	return found
}

func forEach[T any](vs []T, f func(T)) {
	for _, v := range vs {
		f(v)
	}
}

func (t *tree[T]) ascend(iter ItemIteratorG[T]) {
	for _, v := range t.items {
		if !iter(v) {
			return
		}
	}
}

// ItemIterator is btree's non-generic iterator: a defined type over an instantiated generic named func type.
type ItemIterator ItemIteratorG[int]

func ascendInts(t *tree[int], iter ItemIterator) {
	t.ascend((ItemIteratorG[int])(iter))
}

// Twice is a defined type over a same-package named func type, Visit over a generic one, and Stop over another
// package's.
type Doubler func(int) int

type Twice Doubler

// Apply is a method on the defined-over-func type; applier is an interface it satisfies.
func (t Twice) Apply(x int) int { return t(x) + 1 }

type applier interface{ Apply(int) int }

type Visit[T any] ItemIteratorG[T]

type Stop context.CancelFunc

func main() {
	t := &tree[int]{less: func(a, b int) bool { return a < b }}

	for _, v := range []int{5, 1, 4, 1, 3} {
		fmt.Println("insert", v, t.insert(v))
	}

	var got []int
	ascendInts(t, func(v int) bool { got = append(got, v); return v < 4 })
	fmt.Println("ascend:", got)

	var nilIter ItemIterator
	fmt.Println("nil iterator:", nilIter == nil)

	var d Twice = func(x int) int { return 2 * x }
	fmt.Println("twice:", d(21), Doubler(d)(5))

	var a applier = d
	fmt.Println("apply:", d.Apply(4), a.Apply(5))

	var w Visit[string] = func(s string) bool { return len(s) > 2 }
	fmt.Println("visit:", w("go"), ItemIteratorG[string](w)("gopher"))

	ctx, cancel := context.WithCancel(context.Background())
	stop := Stop(cancel)
	stop()
	fmt.Println("stopped:", ctx.Err())

	fmt.Println("count:", t.count([]int{1, 2, 3, 4, 5}), "has:", t.has(4), t.has(2))

	g := iterlib.ItemIteratorG[int](func(v int) bool { return v < 3 })
	fmt.Println("each:", iterlib.Each([]int{1, 2, 3, 4}, func(v int) bool { return v != 2 }),
		iterlib.Each([]int{1, 2, 3, 4}, iterlib.ItemIterator(g)))

	fmt.Printf("types: %T %T %T %T\n", d, w, nilIter, stop)
}
