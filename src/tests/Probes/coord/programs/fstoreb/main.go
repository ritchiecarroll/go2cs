package main

import (
	"fmt"
	"os"
	"unicode/utf8"
)

type W func(string) int

type AW = W

type WW W

type G[T any] func(T) int

type Sprinter func(string, ...any) string

type Errorer func(string, ...any) error

type holder struct {
	W
	name string
}

type list []W

type table map[string][]W

type deep struct {
	in  struct{ f Sprinter }
	arr [2]Sprinter
	m   map[int]struct{ e Errorer }
	p   *Sprinter
}

type maker interface{ make() W }

type impl struct{}

func (impl) make() W { return utf8.RuneCountInString }

func (w W) twice(s string) int { return 2 * w(s) }

func generic[T any](v T, f G[T]) int { return f(v) }

func genStore[T any](v T, f func(T) int) int {
	var g G[T] = f
	return g(v)
}

func multi() (int, W, Sprinter, error) { return 1, utf8.RuneCountInString, fmt.Sprintf, nil }

func deferredResult() (f Errorer) {
	defer func() { f = fmt.Errorf }()
	return nil
}

func choose(n int) Sprinter {
	if n == 0 {
		return nil
	} else if n == 1 {
		return fmt.Sprintf
	}
	return func(f string, a ...any) string { return "lit:" + fmt.Sprintf(f, a...) }
}

func main() {
	var aw AW = utf8.RuneCountInString
	var ww WW = utf8.RuneCountInString
	var g G[string] = utf8.RuneCountInString
	var g1, g2 W = utf8.RuneCountInString, utf8.RuneCountInString
	h := holder{utf8.RuneCountInString, "h"}
	h2 := holder{W: utf8.RuneCountInString}
	h2.W = utf8.RuneCountInString
	l := list{utf8.RuneCountInString, func(s string) int { return -1 }, nil}
	t := table{"a": {utf8.RuneCountInString, utf8.RuneCountInString}, "b": nil}
	t["b"] = append(t["b"], utf8.RuneCountInString)
	fmt.Println(aw("é"), ww("é"), g("éé"), g1("a"), g2("ab"), h.W("é"), h2.W("éé"), h.twice("é"), l[0]("é"), l[1]("é"), l[2] == nil, t["a"][1]("é"), t["b"][0]("é"))
	s := Sprinter(fmt.Sprintf)
	d := deep{p: &s, m: map[int]struct{ e Errorer }{1: {fmt.Errorf}}}
	d.in.f, d.arr[1] = fmt.Sprintf, fmt.Sprintf
	*d.p = fmt.Sprintf
	fmt.Println(d.in.f("%d", 1), d.arr[0] == nil, d.arr[1]("%d", 2), d.m[1].e("%d", 3), (*d.p)("%d", 4))
	n, w, sp, err := multi()
	fmt.Println(n, w("é"), sp("%q", "x"), err, deferredResult()("late %d", 5), choose(0) == nil, choose(1)("%d", 6), choose(2)("%d", 7))
	c := make(chan Sprinter, 1)
	select {
	case c <- fmt.Sprintf:
	default:
	}
	fmt.Println((<-c)("%03d", 8), maker(impl{}).make()("ééé"), generic("éé", utf8.RuneCountInString), genStore("é", utf8.RuneCountInString))
	fs := map[string]Sprinter{"s": fmt.Sprintf, "l": func(f string, a ...any) string { return f }}
	fmt.Println(fs["s"]("%t", true), fs["l"]("raw"))
	for _, f := range [...]W{utf8.RuneCountInString, 2: utf8.RuneCountInString} {
		if f == nil {
			fmt.Print("nil ")
			continue
		}
		fmt.Print(f("é"), " ")
	}
	fmt.Println()
	var a any = fmt.Sprintf
	_, isW := a.(Sprinter)
	_, isF := a.(func(string, ...any) string)
	fmt.Println(isW, isF)
	var plain func(string, ...any) string = fmt.Sprintf
	s = plain
	plain = s
	x := fmt.Sprintf
	s = x
	switch f := any(s).(type) {
	case Sprinter:
		fmt.Println(f("%s", "case"))
	}
	log := func(p func(string, ...any) (int, error)) { p("%s\n", "printf") }
	log(fmt.Printf)
	type printer func(string, ...any) (int, error)
	var pr printer = fmt.Printf
	pr("%s\n", "local type")
	func(p printer) { p("%s\n", "arg") }(fmt.Printf)
	go func(p printer) {}(fmt.Printf)
	fmt.Fprintln(os.Stdout, W(utf8.RuneCountInString).twice("ab"))
}
