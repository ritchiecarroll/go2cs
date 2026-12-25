package main

import "fmt"

type B interface{ foo() int }
type G[T any] interface{ foo() int }
type H[T any] interface{ get() T }
type K[T any] interface{ get() T }
type myint int

func (x myint) foo() int { return int(x) }
func (x myint) get() myint { return x }

func gb[T any](x G[T]) B                         { return x }
func gl[T any](x G[T]) interface{ foo() int }    { return x }
func lg[T any](x interface{ foo() int }) G[T]    { return x }
func bg[T any](x B) G[T]    { return x }
func hk[T any](x H[T]) K[T]    { return x }
func hl[T any](x H[T]) interface{ get() T }    { return x }
func lh[T any](x interface{ get() T }) H[T]    { return x }
func hkint(x H[int]) K[int]    { return x }

func loc[T any](x any) B {
	type L interface{ foo() int }
	l := x.(L)
	return l
}
func loc2[T any](x B) int {
	type L interface{ foo() int }
	var l L = x
	return l.foo()
}
func loc3[T any](x H[T]) T {
	type L interface{ get() T }
	var l L = x
	var k K[T] = l
	return k.get()
}

type P[K comparable, V any] interface {
	foo() int
}

func two[K comparable, V any](x B) P[K, V]      { return x }
func twor[K comparable, V any](x P[K, V]) B      { return x }
func swap[K, V comparable](x P[K, V]) P[V, K]      { return x }

type Lister[T any] interface {
	Len() int
	At(int) T
}
type list[T any] []T

func (l list[T]) Len() int   { return len(l) }
func (l list[T]) At(i int) T { return l[i] }
func size(x interface{ Len() int }) int { return x.Len() }
func total[T any](x Lister[T]) int      { return size(x) }

func main() {
	fmt.Println(total[int](list[int]{1, 2, 3}), total[string](list[string]{"a"}))
	fmt.Println(loc[int](myint(8)), loc2[string](myint(9)), loc3[myint](myint(10)))
	fmt.Println(two[int, string](myint(11)), twor[int, string](myint(12)), swap[int, string](myint(13)))

	fmt.Println(gb[int](myint(1)))
	fmt.Println(gl[int](myint(2)))
	fmt.Println(lg[int](myint(3)))
	fmt.Println(bg[string](myint(4)))
	fmt.Println(hk[myint](myint(5)))
	fmt.Println(hl[myint](myint(6)))
	fmt.Println(lh[myint](myint(7)).get())
	fmt.Println(gl[int](nil) == nil, lg[int](nil) == nil, hkint(nil) == nil)
}
