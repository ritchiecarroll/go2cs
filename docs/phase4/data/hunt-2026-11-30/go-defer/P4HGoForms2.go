package main

import (
	"fmt"
	"slices"
	"strings"
	"sync"
)

type T struct{ name string }

func (t T) val(c chan string)  { c <- "val:" + t.name }
func (t *T) ptr(c chan string) { c <- "ptr:" + t.name }

type I interface{ val(c chan string) }

func ret2() (int, string) { return 4, "four" }

var gc chan string

func pair(n int, s string) { gc <- fmt.Sprint(n, s) }

func generic[K comparable, V any](c chan string, m map[K]V) { c <- fmt.Sprint(len(m)) }

func main() {
	c := make(chan string, 32)
	n := 0
	t := T{"a"}
	go t.val(c) // receiver copied now
	pt := &t
	var i I = T{"iface"}
	go i.val(c)
	f := t.val // method value bound now
	t.name = "changed"
	go pt.ptr(c)
	go f(c)
	go T.val(T{"expr"}, c)
	go (*T).ptr(&T{"pexpr"}, c)
	gc = c
	go pair(ret2())
	go generic(c, map[string]int{"x": 1, "y": 2})
	go func(s ...string) { c <- strings.Join(s, "+") }("v", "w")
	go fmt.Sprint("ignored result")
	var mu sync.Mutex
	mu.Lock()
	go mu.Unlock()
	mu.Lock()
	n += 10
	var got []string
	for len(got) < 9 {
		got = append(got, <-c)
	}
	slices.Sort(got)
	fmt.Println(strings.Join(got, " "))
	fmt.Println(n)
	arr := [3]int{1, 2, 3}
	go func(a [3]int) { a[0] = 100; c <- fmt.Sprint(a) }(arr)
	fmt.Println(<-c, arr)
	go func() { arr[1] = 200; c <- "" }()
	<-c
	fmt.Println(arr)
	defer func() { fmt.Println("deferred sees", pt.name) }()
	t.name = "final"
}
