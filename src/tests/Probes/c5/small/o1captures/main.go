package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
)

type grid [2][2]int
type opts struct {
	name string
	dims grid
	tags []string
}

func (o opts) with(f func(*opts)) opts { f(&o); return o }

func param(o opts, xs []int, m map[string]int, a [2]int) (string, error) {
	defer func() { fmt.Println("param", o, xs, len(m), a) }()
	show := func() string { return fmt.Sprint(o.name, a[0], len(xs)) }
	o.name = "changed"
	xs = append(xs, 4)
	a[0]++
	m = nil
	return show(), nil
}

func multi() (o opts, a [2]int, s []string, e error) {
	defer func() {
		if e != nil {
			o.name += "!"
			a[1] = 7
			s = append(s, e.Error())
		}
	}()
	return opts{name: "m"}, [2]int{1, 1}, []string{"x"}, errors.New("boom")
}

func early(n int) (o opts, err error) {
	defer func(start opts) { fmt.Println("early", start.name == o.name, o.name, err) }(o)
	if n == 0 {
		return
	}
	if o, err := (opts{name: "shadow"}), errors.New("shadowed"); n == 1 {
		return o, err
	}
	switch n {
	case 2:
		o.name = "two"
		return o, nil
	case 3:
		o = opts{name: "three"}
	}
	return o.with(func(p *opts) { p.name += "+" }), nil
}

func closureResult() (get func() opts, set func(string)) {
	var o opts
	get = func() opts { return o }
	set = func(s string) { o.name = s; o.dims[1][1]++ }
	return get, set
}

func files() (names []string, err error) {
	dir, err := os.MkdirTemp("", "x")
	if err != nil {
		return nil, err
	}
	defer func() {
		if e := os.RemoveAll(dir); err == nil {
			err = e
		}
		fmt.Println("removed", len(names), err)
	}()
	for _, n := range []string{"b", "a"} {
		f, err := os.Create(dir + "/" + n)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		defer func() {
			if err != nil {
				fmt.Println("inner", err)
			}
		}()
	}
	es, err := os.ReadDir(dir)
	for _, e := range es {
		names = append(names, e.Name())
	}
	return names, errors.Join(err, errors.New("late"))
}

func goroutines() (sum struct{ a, b int }) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			sum.a += i
			sum.b++
		}()
	}
	wg.Wait()
	return sum
}

func try(f func()) (out struct {
	ok  bool
	msg string
}) {
	defer func() {
		switch r := recover().(type) {
		case nil:
			out.ok = true
		case error:
			out.msg = "error " + r.Error()
		default:
			out.msg = fmt.Sprint("value ", r)
		}
	}()
	f()
	return
}

func main() {
	xs := []int{1, 2, 3}
	fmt.Println(param(opts{name: "orig"}, xs[:2], map[string]int{"a": 1}, [2]int{5, 6}))
	fmt.Println(xs)
	fmt.Println(multi())
	for i := range 5 {
		fmt.Println(early(i))
	}
	get, set := closureResult()
	before := get()
	set("now")
	fmt.Println(before, get())
	fmt.Println(files())
	fmt.Println(goroutines())
	var m map[string]int
	var p *opts
	idx := 5
	fmt.Println(try(func() { m["a"] = 1 }), try(func() { _ = p.name }), try(func() { _ = xs[idx] }), try(func() { panic("s") }), try(func() {}))
	var fs []func() string
	for _, w := range strings.Fields("a b c") {
		o := opts{name: w}
		fs = append(fs, func() string { o.name += w; return o.name })
	}
	for range 2 {
		for _, f := range fs {
			fmt.Print(f(), " ")
		}
	}
	fmt.Println()
}
