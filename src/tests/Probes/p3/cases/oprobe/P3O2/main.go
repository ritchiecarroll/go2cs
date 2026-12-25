// Review probe: type parameters named after predeclared names, in the positions the seat's row does not hold.
package main

import (
	"fmt"
	"reflect"
	"sort"
)

type box[T any] struct {
	v    T
	int  int
	list []T
}

// The receiver names the type parameter after a predeclared name; the declaration does not.
func (b box[int]) get() int { return b.v }

func (b box[int]) forms() string {
	var zero int
	many := []int{b.v, zero}
	m := map[string]int{"k": b.v}
	conv := int(b.v)
	p := new(int)
	*p = b.v
	st := struct {
		int int
		v   string
	}{int: b.v, v: "s"}
	fn := func(x int, more ...int) int {
		if len(more) > 0 {
			return more[0]
		}
		return x
	}
	asserted, ok := any(b.v).(int)
	var arr [2]int
	arr[1] = b.v
	ch := make(chan int, 1)
	ch <- b.v
	return fmt.Sprint(len(many), m["k"], conv, *p, st.int, st.v, fn(zero, b.v), asserted, ok, arr[1], <-ch, b.int)
}

func (b *box[string]) put(v string) {
	b.v = v
	b.list = append(b.list, v)
int:
	for i := range 3 {
		if i == 1 {
			break int
		}
		b.int++
	}
}

func (b box[error]) kind() string {
	switch any(b.v).(type) {
	case error:
		return "the parameter"
	}
	return "other"
}

// A local of the same name hides the receiver's type parameter.
func (b box[bool]) hidden() int {
	if b.int >= 0 {
		bool := 5
		bool++
		return bool + b.int
	}
	return 0
}

type cont[error any] interface {
	get() error
	put(error) cont[error]
}

type cell[error any] struct{ error error }

func (c cell[error]) get() error                        { return c.error }
func (c cell[error]) put(v error) cont[error]           { return cell[error]{error: v} }
func roundTrip[any comparable](c cont[any], v any) bool { return c.put(v).get() == v }

type shower[rune interface{ String() string }] struct{ items []rune }

func (s shower[rune]) show() (out []byte) {
	for _, item := range s.items {
		out = append(out, item.String()...)
	}
	return
}

type word struct{ w string }

func (w word) String() string { return w.w }

func isIt[string any](v any) bool {
	_, ok := v.(string)
	return ok
}

func zeroOf[true any]() (z true) { return }

func pick[false, iota any](a false, b iota, first bool) any {
	if first {
		return a
	}
	return b
}

func sorted[int interface{ ~string | ~float64 }, len ~[]int](xs len) len {
	sort.Slice(xs, func(i, j int2) bool { return xs[i] < xs[j] })
	return xs
}

type int2 = int

func apply[append any, make any](f func(append) make, v append) make { return f(v) }

type tree[comparable any] struct {
	left, right *tree[comparable]
	val         comparable
}

func (t *tree[byte]) walk(visit func(byte)) {
	if t == nil {
		return
	}
	t.left.walk(visit)
	visit(t.val)
	t.right.walk(visit)
}

type alias[uint any] = box[uint]

type pairOf[rune, complex128 any] struct {
	a rune
	b complex128
}

func (p pairOf[uintptr, float32]) swap() pairOf[float32, uintptr] {
	return pairOf[float32, uintptr]{a: p.b, b: p.a}
}

func mapKeys[string comparable, int any](m map[string]int) (keys []string) {
	for k := range m {
		keys = append(keys, k)
	}
	return
}

func nested[int any](v int) func() []int {
	return func() []int {
		inner := func(w int) []int { return []int{w, v} }
		return inner(v)
	}
}

func main() {
	b := box[string]{v: "s", int: 2}
	fmt.Println("01", b.get(), b.forms())
	b.put("t")
	fmt.Println("02", b.v, b.list, b.int, box[error]{v: fmt.Errorf("e")}.kind(), box[int]{v: 1}.kind(), b.hidden())
	var c cont[int] = cell[int]{error: 3}
	fmt.Println("03", c.get(), c.put(4).get(), roundTrip(c, 9), roundTrip[string](cell[string]{}, "x"))
	fmt.Println("04", string(shower[word]{items: []word{{"a"}, {"b"}}}.show()), isIt[int](1), isIt[int]("s"), isIt[word](word{}))
	fmt.Println("05", zeroOf[int](), zeroOf[string]() == "", zeroOf[*int]() == nil, pick(1, "b", true), pick(1, "b", false))
	fmt.Println("06", sorted([]string{"b", "a"}), sorted([]float64{2, 1}), apply(func(i int) string { return fmt.Sprint(i + 1) }, 4))
	t := &tree[int]{val: 2, left: &tree[int]{val: 1}, right: &tree[int]{val: 3}}
	sum := 0
	t.walk(func(v int) { sum = sum*10 + v })
	a := alias[bool]{v: true, int: 1}
	fmt.Println("07", sum, a.get(), a.forms())
	p := pairOf[int, string]{a: 1, b: "b"}.swap()
	fmt.Println("08", p.a, p.b, len(mapKeys(map[string]int{"k": 1})), nested(7)())
	fmt.Printf("09 %T %T %T %v %v\n", b, c, p, reflect.TypeOf(t).String(), reflect.TypeOf(a).Name())
	f := zeroOf[float64]
	g := isIt[error]
	fmt.Println("10", f(), g(fmt.Errorf("e")), g(1))
}
