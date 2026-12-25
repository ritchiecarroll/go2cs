package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

type T struct {
	s any
	t string
}
type G[E any] struct{ v E }
type S string
type I interface{ M(any, string) string }
type M struct{}

func (M) M(a any, s string) string { return fmt.Sprint(a, s) }

func id[E any](e E) E                       { return e }
func pair[A, B any](a A, b B) string        { return fmt.Sprint(a, b) }
func many[E any](e ...E) int                { return len(e) }
func plain(s string, a any) string          { return s + fmt.Sprint(a) }
func vs(s ...string) string                 { return strings.Join(s, "|") }
func lk[K comparable, V any](m map[K]V, k K) V { return m[k] }
func two(i int) (any, string)               { return "abcdef"[i:], "abcdef"[:i] }
func one(i int) string                      { return "abcdef"[i:] }
func str[E ~string](e E) int                { return len(e) }

func main() {
	i := 1
	var a any
	a = "abc"[i:]
	fmt.Println(a)
	a, b := any("abc"[i:]), "abc"[:i]
	fmt.Println(a, b)
	a, b = "xyz"[i:], "xyz"[:i]
	fmt.Println(a == "yz"[0:], a != "yz"[:i], b)
	var c, d any = "abc"[i:], "abc"[:]
	fmt.Println(c, d)
	var e, f string = "abc"[i:], "abc"[:i]
	g, h := "abc"[i:], "abc"[:]
	fmt.Println(e, f, g, h)
	fmt.Println(id("abc"[i:]), pair("abc"[i:], 1), many("abc"[i:], "abc"[:i]), id[string]("abc"[i:]), str("abc"[i:]))
	fmt.Println(plain("abc"[i:], "abc"[:i]), vs("abc"[i:], "abc"[:i]), vs("abc"[i:]))
	fmt.Println(lk(map[string]int{"bc": 7}, "abc"[i:]))
	fmt.Println(two(3))
	fmt.Println(one(4))
	fmt.Println(T{s: "abc"[i:], t: "abc"[:i]}, T{"abc"[i:], "abc"[:i]}, G[any]{"abc"[i:]}, G[string]{"abc"[i:]}, G[any]{v: "abc"[i:]})
	fmt.Println([]any{"abc"[i:], 1}, [2]any{1: "abc"[i:]}, []string{"abc"[i:]}, [2]string{1: "abc"[i:]}, map[string]string{"abc"[i:]: "abc"[:i]})
	fmt.Println(map[any]any{"abc"[i:]: "abc"[:i]}, []T{{"abc"[i:], "abc"[:i]}}, map[any]int{"bc": 3}["abc"[i:]], []*T{{s: "abc"[i:]}}[0].s)
	ch := make(chan any, 2)
	ch <- "abc"[i:]
	cs := make(chan string, 2)
	cs <- "abc"[i:]
	fmt.Println(<-ch, <-cs)
	select {
	case ch <- "abc"[i:]:
	default:
	}
	fmt.Println(<-ch)
	for j, r := range "héllo"[i:] {
		fmt.Print(j, r, " ")
	}
	for range ("ab"[i:]) {
		fmt.Println("once")
	}
	for j := range "abcd"[i:] {
		fmt.Print(j)
	}
	fmt.Println()
	fmt.Println(append([]any{}, "abc"[i:]), append([]string{}, "abc"[i:], "abc"[:i]), string(append([]byte{}, "abc"[i:]...)))
	bs := make([]byte, 2)
	fmt.Println(copy(bs, "abc"[i:]), string(bs), min("abc"[i:], "abc"[:i]), max("b"[:i], "abc"[:i], "c"), len("abc"[i:]))
	ms := map[string]int{"bc": 1}
	delete(ms, "abc"[i:])
	ms["abc"[:i]]++
	ms["abc"[i:]] = 4
	fmt.Println(ms, S("abc"[i:]), string("abc"[i:]), []byte("abc"[i:]), []rune("abc"[i:]), any("abc"[i:]))
	var x any = "bc"
	switch x {
	case "abc"[i:]:
		fmt.Println("case sliced")
	}
	switch ("abc"[i:]) {
	case "bc":
		fmt.Println("tag sliced")
	}
	switch "abc"[i:] {
	case "bc":
		fmt.Println("tag sliced, one clause and a fall")
		fallthrough
	case "z":
		fmt.Println("z")
	}
	switch y := "abc"[i:]; {
	case y == "bc":
		fmt.Println("y")
	}
	switch any("abc"[i:]).(type) {
	case string:
		fmt.Println("string")
	}
	switch {
	case "abc"[i:] == "bc", "abc"[i:] == b:
		fmt.Println("expr switch")
	}
	func() {
		defer func() { fmt.Println(recover()) }()
		panic("abc"[i:])
	}()
	func() {
		defer fmt.Println("abc"[i:], 1)
		defer func(s string, a any) { fmt.Println(s, a) }("abc"[i:], "abc"[:i])
		defer plain("abc"[i:], "abc"[:i])
	}()
	done := make(chan bool)
	go func(s string, a any) { fmt.Println(s, a); done <- true }("abc"[i:], "abc"[:i])
	<-done
	fn := func(k int) string { return "abc"[k:] }
	fa := func(k int) any { return "abc"[k:] }
	fmt.Println(fn(1), fa(2))
	var im I = M{}
	fmt.Println(im.M("abc"[i:], "abc"[:i]), M.M(M{}, "abc"[i:], "abc"[:i]), I.M(im, "abc"[i:], "abc"[:i]))
	fmt.Println("abcdef"[1:][i:], "abcdef"[1:][i:3] == "cd", "abcdef"[1:][i], id("abcdef"[1:][i:]))
	fmt.Println(`raw\x`[i:], ("abc")[i:], ("abc" + "def")[i:], ("abc"[i:]), "abc"[i:]+"d", "a"+"abc"[i:])
	fmt.Println(errors.New("abc"[i:]), sort.SearchStrings([]string{"bc"}, "abc"[i:]), strings.Repeat("  "[i:], 2)+"x")
	fmt.Printf("%s %v %q %T\n", "abc"[i:], "abc"[:i], "abc"[i:], "abc"[i:])
	println2("abc"[i:])
	st := struct {
		s any
		t string
	}{"abc"[i:], "abc"[:i]}
	st.s = "abc"[:]
	st.t = "abc"[:]
	p := &st.s
	*p = "xyz"[i:]
	arr := [1]any{}
	arr[0] = "abc"[i:]
	fmt.Println(st, arr, *p)
	q := new(string)
	*q = "abc"[i:]
	fmt.Println(*q, len(*q), "abc"[len("abc"[i:]):])
	if s := "abc"[i:]; s != "" {
		fmt.Println(s)
	}
	var u, w any
	u, w = "abc"[i:], "abc"[:i]
	fmt.Println(u, w, fmt.Sprint(func() any { return "abc"[i:] }()))
}

func println2(a ...any) { fmt.Println(a...) }
