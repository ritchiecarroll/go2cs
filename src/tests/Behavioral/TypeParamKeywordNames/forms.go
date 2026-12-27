package main

import (
	"cmp"
	"errors"
	"fmt"
	"sort"
	"strings"
)

func conv[in, out any](x in, f func(in) out) out { return f(x) }

func pick[object, T any](o object, t T) (object, T) { return o, t }

type pair[string_, event any] struct {
	a string_
	b event
}

func (p pair[string_, event]) swap() pair[event, string_] { return pair[event, string_]{p.b, p.a} }

func (p *pair[string_, event]) set(a string_, b event) *pair[string_, event] {
	p.a, p.b = a, b
	return p
}

// Every place that writes a type: zero values, casts, assertions, containers, closures.
func all[in comparable, out any, params interface{ ~[]in }](xs params, f func(in) (out, error)) (res []out, m map[in]*out, err error) {
	var zero out
	seen := make(map[in]bool, len(xs))
	m = map[in]*out{}
	queue := make(chan in, len(xs))
	add := func(x in) (y out, _ error) {
		y, err := f(x)
		if err != nil {
			return zero, err
		}
		return y, nil
	}
	for _, x := range xs {
		if seen[x] {
			continue
		}
		seen[x] = true
		queue <- x
		y, err := add(x)
		if err != nil {
			return nil, nil, fmt.Errorf("%v: %w", x, err)
		}
		p := new(out)
		*p = y
		m[x] = p
		res = append(res, y)
	}
	if len(res) == 0 {
		res = append(res, zero)
	}
	close(queue)
	return res, m, nil
}

func kinds[object any](v any) string {
	switch x := v.(type) {
	case object:
		return fmt.Sprintf("object %v", x)
	case []object:
		return fmt.Sprintf("objects %d", len(x))
	case func() object:
		return fmt.Sprintf("func %v", x())
	}
	if _, ok := v.(map[string]object); ok {
		return "map"
	}
	return "other"
}

type number interface {
	~int | ~int64 | ~float64
}

func sum[params number](xs ...params) (total params) {
	for _, x := range xs {
		total += x
	}
	return total + params(1)
}

type stringer interface{ String() string }

type id int

func (i id) String() string { return fmt.Sprintf("#%d", int(i)) }

func join[event stringer](es []event) string {
	parts := make([]string, 0, len(es))
	for _, e := range es {
		parts = append(parts, e.String())
	}
	return strings.Join(parts, ",")
}

// A constraint that names the parameter.
type setter[base any] interface {
	*base
	Set(string)
}

type conf struct{ v string }

func (c *conf) Set(s string) { c.v = s }

func build[base any, ref setter[base]](s string) base {
	var b base
	ref(&b).Set(s)
	return b
}

type ordered[lock any] interface{ Less(lock) bool }

func (i id) Less(o id) bool { return i < o }

func smallest[lock ordered[lock]](xs ...lock) lock {
	best := xs[0]
	for _, x := range xs[1:] {
		if x.Less(best) {
			best = x
		}
	}
	return best
}

// A generic list, embedded in another generic type.
type list[object any] struct {
	head *node[object]
	size int
}

type node[object any] struct {
	value object
	next  *node[object]
}

func (l *list[object]) push(v object) { l.head, l.size = &node[object]{v, l.head}, l.size+1 }

func (l *list[object]) each(yield func(int, object) bool) {
	i := 0
	for n := l.head; n != nil; n = n.next {
		if !yield(i, n.value) {
			return
		}
		i++
	}
}

type named[is cmp.Ordered, operator any] struct {
	list[operator]
	names map[is]operator
}

func (n *named[is, operator]) put(k is, v operator) {
	if n.names == nil {
		n.names = make(map[is]operator)
	}
	n.names[k] = v
	n.push(v)
}

func (n *named[is, operator]) keys() []is {
	keys := []is{}
	for k := range n.names {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return cmp.Less(keys[i], keys[j]) })
	return keys
}

type fn[in, out any] func(in) out

func (f fn[in, out]) then(g fn[out, out]) fn[in, out] { return func(x in) out { return g(f(x)) } }

type source[out any] interface{ next() (out, bool) }

type counter struct{ n int }

func (c *counter) next() (int, bool) { c.n++; return c.n, c.n < 4 }

func drain[out any](s source[out]) (all []out) {
	for v, ok := s.next(); ok; v, ok = s.next() {
		all = append(all, v)
	}
	return
}

func forms() {
	fmt.Println(conv(3, func(i int) string { return fmt.Sprint(i, "!") }), conv[string, int]("abc", func(s string) int { return len(s) }))
	fmt.Println(pick("o", 2.5))
	p := pair[int, string]{1, "b"}
	fmt.Printf("%v %+v %T\n", p.swap(), p.set(2, "c"), p)
	res, m, err := all([]int{3, 1, 3}, func(i int) (string, error) { return strings.Repeat("x", i), nil })
	fmt.Println(res, len(m), *m[3], err)
	_, _, err = all([]string{"q"}, func(string) (int, error) { return 0, errors.New("no") })
	fmt.Println(err)
	fmt.Println(kinds[int](1), kinds[int]([]int{1}), kinds[string](func() string { return "f" }), kinds[int](map[string]int{}), kinds[int]("s"))
	fmt.Println(sum(1, 2), sum(1.5), sum[int64](), join([]id{1, 2}), build[conf]("set").v, smallest(id(3), 1, 2))
	var l list[string]
	l.push("a")
	l.push("b")
	for i, v := range l.each {
		fmt.Print(i, v, " ")
	}
	var n named[string, float64]
	n.put("z", 1)
	n.put("a", 2)
	fmt.Println(n.keys(), n.size, n.head.value, n.names)
	f := fn[int, string](func(i int) string { return fmt.Sprint(i) }).then(strings.ToUpper).then(func(s string) string { return s + s })
	fmt.Println(f(7), drain[int](&counter{}))
	fmt.Printf("%T %T %T\n", l, n, f)
}
