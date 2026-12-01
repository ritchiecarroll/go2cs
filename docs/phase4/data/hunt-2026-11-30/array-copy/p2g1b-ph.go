package main

import "fmt"

type arr [2]int

func (a arr) First(n int) int { return a[0] + n }

func (a arr) Self() arr { return a }

type selfer[T any] interface {
	First(n int) int
	Self() T
}

type box[T any] struct{ v T }

func idArr(a arr) arr { return a }

func pick[T any](x T, n int) T { return x }

func vfirst[T any](xs ...T) T { return xs[0] }

func nestedFunc[T any](f func(T) T, x T, mut func() int) T { return pick(f(x), mut()) }

func nestedSelf[T selfer[T]](x T, mut func() int) T { return pick(x.Self(), mut()) }

func nestedLit[T any](x T, mut func() int) T { return pick(box[T]{x}, mut()).v }

func nestedSlice[T any](x T, mut func() int) T { return pick([]T{x}, mut())[0] }

func nestedAny[T any](x T, mut func() int) any { return pick(any(x), mut()) }

func nestedVar[T any](x T, mut func() int) T { return pick(vfirst(x), mut()) }

func addr[T any](x T, mut func() int) T {
	p := &x
	mut()
	return *p
}

func methodValue[T selfer[T]](x T, mut func() int) int {
	g := x.First
	mut()
	return g(0)
}

func boxLater[T any](x T, mut func() int) T {
	b := box[T]{x}
	mut()
	return b.v
}

func appendLater[T any](x T, mut func() int) T {
	s := append([]T(nil), x)
	mut()
	return s[0]
}

func funcLater[T any](f func(T) T, x T, mut func() int) T {
	y := f(x)
	mut()
	return y
}

func selfLater[T selfer[T]](x T, mut func() int) T {
	y := x.Self()
	mut()
	return y
}

func main() {
	var src arr
	reset := func() { src = arr{1, 2} }
	mut := func() int { src[0] = 9; return 0 }
	reset()
	fmt.Println(nestedFunc(idArr, src, mut))
	reset()
	fmt.Println(nestedSelf(src, mut))
	reset()
	fmt.Println(nestedLit(src, mut))
	reset()
	fmt.Println(nestedSlice(src, mut))
	reset()
	fmt.Println(nestedAny(src, mut))
	reset()
	fmt.Println(nestedVar(src, mut))
	reset()
	fmt.Println(addr(src, mut))
	reset()
	fmt.Println(methodValue(src, mut))
	reset()
	fmt.Println(boxLater(src, mut))
	reset()
	fmt.Println(appendLater(src, mut))
	reset()
	fmt.Println(funcLater(idArr, src, mut))
	reset()
	fmt.Println(selfLater(src, mut))
}
