package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"sync"
)

type alias[in any] = map[string]in

type either[in, out any] interface {
	Left() (in, bool)
	Right() (out, bool)
}

type left[in, out any] struct{ v in }

func (l left[in, out]) Left() (in, bool)       { return l.v, true }
func (l left[in, out]) Right() (o out, _ bool) { return }

type tree[object any] struct {
	l, r *tree[object]
	v    object
}

func (t *tree[object]) walk() iter.Seq[object] {
	return func(yield func(object) bool) { t.push(yield) }
}

func (t *tree[object]) push(yield func(object) bool) bool {
	return t == nil || t.l.push(yield) && yield(t.v) && t.r.push(yield)
}

// Local types and unnamed structs over the parameter, a goroutine, a deferred call.
func local[params comparable, out any](xs []params, f func(params) out) string {
	type row struct {
		key params
		val out
	}
	rows := []row{}
	cells := []struct {
		in  params
		out out
	}{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, x := range xs {
		wg.Add(1)
		go func(x params) {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			rows = append(rows, row{x, f(x)})
			cells = append(cells, struct {
				in  params
				out out
			}{x, f(x)})
		}(x)
	}
	wg.Wait()
	slices.SortFunc(rows, func(a, b row) int { return slices.Index(xs, a.key) - slices.Index(xs, b.key) })
	return fmt.Sprintf("%+v %d %T", rows, len(cells), rows[0])
}

type set[lock comparable] map[lock]struct{}

func (s set[lock]) add(vs ...lock) set[lock] {
	for _, v := range vs {
		s[v] = struct{}{}
	}
	return s
}

func (s set[lock]) sorted(less func(a, b lock) int) []lock {
	return slices.SortedFunc(maps.Keys(s), less)
}

type vec[fixed ~float64 | ~int] []fixed

func (v vec[fixed]) dot(w vec[fixed]) (sum fixed) {
	for i := range v {
		sum += v[i] * w[i]
	}
	return
}

func sub[string_ ~[]object, object comparable](s string_, x object) string_ {
	return s[slices.Index(s, x):]
}

func text[string_ ~string | ~[]byte](s string_) int { return len(s[1:]) + int(s[0]) }

func chans[event any](in <-chan event, out chan<- event) {
	for e := range in {
		out <- e
	}
	close(out)
}

type cache[in comparable, out any] struct {
	sync.Mutex
	m    map[in]out
	load func(in) (out, error)
}

func (c *cache[in, out]) get(k in) (v out, err error) {
	c.Lock()
	defer c.Unlock()
	if v, ok := c.m[k]; ok {
		return v, nil
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("load %v: %v", k, r)
		}
	}()
	if v, err = c.load(k); err == nil {
		if c.m == nil {
			c.m = make(map[in]out)
		}
		c.m[k] = v
	}
	return
}

type namer interface{ Name() string }
type click struct{ n string }

func (c click) Name() string { return c.n }

type bus[event namer] struct{ hs []func(event) }

func (b *bus[event]) on(h func(event)) { b.hs = append(b.hs, h) }
func (b *bus[event]) emit(e event) string {
	for _, h := range b.hs {
		h(e)
	}
	return e.Name()
}

func containers() {
	var e either[int, string] = left[int, string]{5}
	fmt.Println(e.Left())
	fmt.Println(e.Right())
	if l, ok := e.(left[int, string]); ok {
		fmt.Printf("%T %v\n", l, l)
	}
	fmt.Println(alias[int]{"a": 1})
	t := &tree[string]{v: "m", l: &tree[string]{v: "a"}, r: &tree[string]{v: "z"}}
	fmt.Println(slices.Collect(t.walk()))
	fmt.Println(local([]string{"b", "a"}, func(s string) int { return int(s[0]) }))
	fmt.Println(set[int]{}.add(3, 1, 2).sorted(func(a, b int) int { return a - b }), vec[float64]{1, 2}.dot(vec[float64]{3, 4}), vec[int]{1}.dot(vec[int]{2}))
	fmt.Println(sub([]int{1, 2, 3}, 2), text("abc"), text([]byte("abc")))
	in, out := make(chan int, 2), make(chan int, 2)
	in <- 1
	in <- 2
	close(in)
	chans(in, out)
	for v := range out {
		fmt.Print(v, " ")
	}
	c := cache[string, int]{load: func(s string) (int, error) {
		if s == "p" {
			panic("boom")
		}
		return len(s), nil
	}}
	fmt.Println(c.get("abc"))
	fmt.Println(c.get("p"))
	get := c.get
	fmt.Println(get("abc"))
	b := bus[click]{}
	b.on(func(c click) { fmt.Print("clicked ", c.n, "; ") })
	fmt.Println(b.emit(click{"x"}))
	f := text[string]
	fmt.Println(f("zz"))
}
