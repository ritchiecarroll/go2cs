package main

import (
	"errors"
	"fmt"
	"sort"
)

type inner struct{ N int }

func (i inner) Get() int { return i.N }

type getter interface{ Get() int }

type myErr struct{ code int }

func (e myErr) Error() string { return fmt.Sprint("code ", e.code) }

func g1() getter {
	return struct {
		inner
		Z int
	}{inner{1}, 2}
}
func g2() getter { return struct{ getter }{inner{7}} }
func e1() error {
	return struct {
		error
		at string
	}{myErr{3}, "here"}
}
func e2() error {
	return struct {
		myErr
		at string
	}{myErr{4}, "there"}
}

func describe(err error) string {
	switch v := err.(type) {
	case struct {
		error
		at string
	}:
		var m myErr
		return fmt.Sprint("wrap ", v.at, " ", errors.As(v.error, &m), " ", m.code)
	case struct {
		myErr
		at string
	}:
		return fmt.Sprint("val ", v.at, " ", v.code)
	case nil:
		return "nil"
	}
	return "other"
}

func get(x getter) string {
	switch v := x.(type) {
	case struct {
		inner
		Z int
	}:
		return fmt.Sprint("inner ", v.N, v.Z, v.Get())
	case struct{ getter }:
		return "getter " + get(v.getter)
	case inner:
		return fmt.Sprint("plain ", v.N)
	}
	return "other"
}

// both types in one function, one a subset, and one only in another order
func classify(x any) (s string) {
	if v, ok := x.(struct {
		Name string
		Age  int
	}); ok {
		s += "NA" + v.Name
	}
	if v, ok := x.(struct {
		Age  int
		Name string
	}); ok {
		s += "AN" + v.Name
	}
	if v, ok := x.(struct{ Name string }); ok {
		s += "N" + v.Name
	}
	return
}

// the old rule accepted a value with FEWER field names than asked; it panicked or half filled
func people() []any {
	return []any{
		struct {
			Name string
			Age  int
		}{"a", 1},
		struct {
			Age  int
			Name string
		}{2, "b"},
		struct{ Name string }{"c"},
		struct{ Name any }{"d"},
	}
}

// channel, closure and map transport between functions
func produce(ch chan<- any) {
	for i := range 3 {
		ch <- struct {
			I int
			S []int
		}{i, make([]int, i)}
	}
	close(ch)
}

func main() {
	v, ok := g1().(struct {
		inner
		Z int
	})
	fmt.Println(v.N, v.Z, ok)
	w, ok := g2().(struct{ getter })
	fmt.Println(w.Get(), ok)
	fmt.Println(get(g1()), "|", get(g2()), "|", get(inner{5}))
	fmt.Println(describe(e1()), "|", describe(e2()), "|", describe(nil), "|", describe(myErr{1}))
	for _, p := range people() {
		fmt.Print(classify(p), " ")
	}
	fmt.Println()
	ch := make(chan any)
	go produce(ch)
	n := 0
	for x := range ch {
		r := x.(struct {
			I int
			S []int
		})
		n += r.I * len(r.S)
	}
	fmt.Println(n)
	m := map[string]any{"a": people()[0], "b": people()[1]}
	keys := []string{}
	for k, x := range m {
		if _, ok := x.(struct {
			Age  int
			Name string
		}); ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	fmt.Println(keys)
	f := func() any { return struct{ Name string }{"closure"} }
	fmt.Println(classify(f()), f().(struct{ Name string }).Name)
}
