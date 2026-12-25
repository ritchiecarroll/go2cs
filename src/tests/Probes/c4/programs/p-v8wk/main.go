package main

import (
	"fmt"
	"reflect"
)

type Lookup[K, V any] interface{ Get(K) V }
type impl struct{}

func (impl) Get(k string) int { return len(k) }

type Gen[V any] = Lookup[string, V]
type Limiter Lookup[string, int]
type Limiter2 interface{ Lookup[string, int] }
type GPair *point
type point struct{ x int }
type P2 GPair
type GG[V any] interface{ M(V) }

func main() {
	var g Gen[int] = impl{}
	var l Limiter = impl{}
	var l2 Limiter2 = impl{}
	var p GPair = &point{4}
	var q P2 = P2(p)
	fmt.Println(g.Get("abc"), l.Get("a"), l2.Get(""), p.x, q.x)
	fmt.Println(reflect.TypeFor[Limiter]().Name(), reflect.TypeFor[Limiter2]().Name())
	_, ok := any(&l).(*Lookup[string, int])
	fmt.Println(ok)
}
