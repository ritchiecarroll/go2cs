package main

import (
	"fmt"
	"io"
	"strings"
)

type T any

type R io.Reader

type E error

type S fmt.Stringer

type Box[K any, V any] struct {
	k K
	v V
}

func (b Box[K, V]) Get() V { return b.v }

type (
	BoxT  = Box[T, T]
	BoxR  = Box[string, R]
	List  = []T
	Dict  = map[string]T
	Two   = Box[[]T, map[int]R]
	Fn    = func(T) R
	Chan  = chan T
	Ptr   = *Box[T, E]
	Errs  = []E
	Strs  = map[string]S
	Plain = Box[any, error]
	Arr   = [2]T
)

type word string

func (w word) String() string { return "w:" + string(w) }

func use(l List, d Dict, b BoxT) string { return fmt.Sprint(l, d, b, len(l), len(d)) }

func main() {
	b := BoxT{1, "x"}
	fmt.Println(b.Get(), b.k, fmt.Sprintf("%T", b.v))
	r := BoxR{"r", strings.NewReader("read")}
	data, err := io.ReadAll(r.Get())
	fmt.Println(string(data), err)
	fmt.Println(use(List{1, "two", nil}, Dict{"a": 1.5}, BoxT{true, nil}))
	t := Two{[]T{1}, map[int]R{2: strings.NewReader("q")}}
	fmt.Println(len(t.k), len(t.Get()))
	var f Fn = func(x T) R { return strings.NewReader(fmt.Sprint(x)) }
	data, _ = io.ReadAll(f(42))
	fmt.Println(string(data))
	c := make(Chan, 1)
	c <- "sent"
	fmt.Println(<-c)
	var p Ptr = &Box[T, E]{1, fmt.Errorf("e")}
	fmt.Println(p.Get(), p.k)
	es := Errs{io.EOF, nil}
	fmt.Println(es[0] == io.EOF, es[1] == nil, len(es))
	ss := Strs{"a": word("b")}
	fmt.Println(ss["a"], ss["a"].String())
	pl := Plain{1, io.EOF}
	fmt.Println(pl.Get(), pl.k)
	var a Arr
	a[1] = 5
	fmt.Println(a, len(a))
}
