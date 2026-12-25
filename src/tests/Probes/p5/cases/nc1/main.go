package main

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
)

type W struct {
	N int
	C <-chan int
}
type G[T comparable] struct{ V T }

func eq[T comparable](a, b T) bool            { return a == b }
func eqa[T comparable](a, b T) bool           { return any(a) == any(b) }
func zero[T comparable](a T) bool             { var z T; return a == z }
func has[T comparable](m map[T]int, k T) bool { _, ok := m[k]; return ok }
func geq[T comparable](a, b G[T]) bool        { return a == b }

func nres() (c <-chan int) { return }
func nil1() <-chan int     { return nil }

func main() {
	var w W
	l := W{}
	c := make(chan int)
	x, y := W{C: c}, W{}
	y.C = c
	var r <-chan int
	var arr [2]<-chan int
	sl := make([]<-chan int, 2)
	mp := map[int]<-chan int{}
	fmt.Println("1 field", eq(w.C, l.C), eqa(w.C, l.C), any(w.C) == any(l.C), w.C == l.C)
	fmt.Println("2 var", eq(w.C, r), eqa(w.C, r), any(w.C) == any(r))
	fmt.Println("3 array", eq(arr[0], r), any(arr[0]) == any(r), reflect.DeepEqual(arr, [2]<-chan int{nil, nil}), reflect.DeepEqual(arr[0], r))
	fmt.Println("4 slice", eq(sl[0], r), any(sl[0]) == any(r), reflect.DeepEqual(sl, []<-chan int{nil, nil}), reflect.DeepEqual(sl[0], r), slices.Equal(sl, []<-chan int{nil, r}), slices.Contains(sl, r), slices.Index(sl, l.C))
	fmt.Println("5 map", eq(mp[1], r), any(mp[1]) == any(r), reflect.DeepEqual(mp[1], r), reflect.DeepEqual(map[int]<-chan int{1: nil}, map[int]<-chan int{1: r}))
	fmt.Println("6 results", eq(nres(), nil1()), any(nres()) == any(nil1()), reflect.DeepEqual(nres(), r), reflect.DeepEqual(nil1(), r))
	fmt.Println("7 struct", eq(w, l), eqa(w, l), any(w) == any(l), eq(x, y), any(x) == any(y), reflect.DeepEqual(x, y), reflect.DeepEqual(&x, &y))
	fmt.Println("8 zero", zero(w), zero(l), zero(w.C), zero(r), zero(x))
	fmt.Println("9 key", has(map[W]int{l: 1}, w), has(map[<-chan int]int{r: 1}, w.C), map[any]int{l: 1}[w], map[any]int{r: 1}[w.C], map[any]int{w.C: 1}[r])
	fmt.Println("10 generic struct", geq(G[<-chan int]{}, G[<-chan int]{V: r}), reflect.DeepEqual(G[<-chan int]{}, G[<-chan int]{V: r}), G[W]{} == G[W]{V: l}, reflect.DeepEqual(G[W]{}, G[W]{V: l}))
	var m sync.Map
	m.Store(r, 1)
	_, ok := m.Load(w.C)
	_, ok2 := m.Load(nil1())
	fmt.Println("11 sync.Map", ok, ok2)
	v := reflect.ValueOf(w).Field(1)
	fmt.Println("12 reflect", v.Interface() == any(r), v.Interface() == reflect.ValueOf(l).Field(1).Interface(), v.Equal(reflect.ValueOf(r)), reflect.ValueOf(l).Field(1).Equal(v), v.Comparable())
	fmt.Printf("13 %T %T %T %T %T %T\n", w.C, l.C, arr[0], sl[0], mp[1], v.Interface())
	fmt.Println("14 dynamic", any(c) == any(r), any(x.C) == any(c), eq(x.C, y.C), any(x.C) == any(y.C), reflect.DeepEqual(any(x.C), any(c)))
	z := reflect.Zero(reflect.TypeFor[W]()).Interface()
	n := reflect.New(reflect.TypeFor[W]()).Interface().(*W)
	fmt.Println("15 made", z == any(w), z == any(l), reflect.DeepEqual(z, l), reflect.DeepEqual(n, &W{}), *n == l, any(n.C) == any(r), reflect.DeepEqual(n, &w))
	var s1, s2 struct {
		W
		D chan<- string
	}
	s2.D = nil
	s2.W = W{}
	fmt.Println("16 embedded", s1 == s2, any(s1) == any(s2), reflect.DeepEqual(s1, s2), reflect.DeepEqual(&s1, &s2))
	w = W{N: 1}
	w = *new(W)
	fmt.Println("17 cleared", reflect.DeepEqual(w, W{}), func() bool {
		p := &W{}
		*p = W{}
		clear(sl)
		return reflect.DeepEqual(*p, w) && reflect.DeepEqual(sl, []<-chan int{nil, nil})
	}())
}
