package main

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
)

type A3 [3]int

type S struct {
	a [2]int
	n int
}

type P struct {
	p *int
	a [1]string
}

type Box[V any] struct {
	v V
	n int
}

func (b Box[V]) get() V       { return b.v }
func (b *Box[V]) zero() (z V) { return }
func (b *Box[V]) swap(v V) (old V) {
	old, b.v = b.v, v
	return
}

type Pair[K comparable, V any] struct {
	k K
	v V
}

type Node[V any] struct {
	v    V
	next *Node[V]
}

type Stack[V any] struct{ xs []V }

func (s *Stack[V]) push(v V) { s.xs = append(s.xs, v) }
func (s *Stack[V]) pop() (v V, ok bool) {
	if len(s.xs) == 0 {
		return
	}
	v, s.xs = s.xs[len(s.xs)-1], s.xs[:len(s.xs)-1]
	return v, true
}

type Cache[K comparable, V any] struct{ m map[K]V }

func (c *Cache[K, V]) get(k K) (V, bool) { v, ok := c.m[k]; return v, ok }
func (c *Cache[K, V]) must(k K) V        { return c.m[k] }

func zeroOf[V any]() (z V) { return }

func recovered[V any](one V) (r V) {
	defer func() { recover() }()
	if any(one) != nil {
		panic("x")
	}
	return one
}

func first[V any](xs []V) V {
	if len(xs) == 0 {
		var z V
		return z
	}
	return xs[0]
}

func line(name, label string, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "|", label, "| PANIC", e)
		}
	}()
	fmt.Println(name, "|", label, "|", f())
}

func run[V comparable](name string, one V, set func(*V)) {
	line(name, "var", func() string {
		var z, y V
		set(&y)
		return fmt.Sprint(z, y, z == y, z == *new(V))
	})
	line(name, "new", func() string {
		p, q := new(V), new(V)
		set(p)
		return fmt.Sprint(*p, *q, *p == *q)
	})
	line(name, "named result", func() string {
		z, y := zeroOf[V](), zeroOf[V]()
		set(&y)
		f := func() (r V) { return }
		return fmt.Sprint(z, y, f(), f() == z)
	})
	line(name, "recovered", func() string { r := recovered(one); set(&r); return fmt.Sprint(r, recovered(one)) })
	line(name, "first", func() string { return fmt.Sprint(first[V](nil), first([]V{one}), first([]V{})) })
	line(name, "box", func() string {
		var b Box[V]
		c := Box[V]{n: 1}
		set(&c.v)
		pb := new(Box[V])
		return fmt.Sprint(b, c, *pb, b.get(), pb.zero(), b == *pb)
	})
	line(name, "box swap", func() string {
		var b Box[V]
		o1 := b.swap(one)
		o2 := b.swap(one)
		set(&o1)
		return fmt.Sprint(o1, o2, b, b.swap(*new(V)), b)
	})
	line(name, "pair node", func() string {
		p := Pair[string, V]{k: "k"}
		q := new(Pair[V, V])
		n := &Node[V]{}
		n.next = &Node[V]{v: one}
		set(&q.k)
		return fmt.Sprint(p, *q, n.v, n.next.v, n.next.next == nil, p.v == q.v)
	})
	line(name, "anonymous struct", func() string {
		s := struct {
			a V
			b int
		}{b: 1}
		var t struct{ a, b V }
		set(&t.b)
		return fmt.Sprint(s, t, s.a == t.a)
	})
	line(name, "slice", func() string {
		xs := make([]V, 2, 4)
		set(&xs[1])
		ys := xs[:4]
		return fmt.Sprint(xs, ys, ys[3] == *new(V))
	})
	line(name, "append", func() string {
		var xs []V
		var z V
		xs = append(xs, z, one)
		xs = append(xs, make([]V, 2)...)
		set(&xs[0])
		return fmt.Sprint(xs, z)
	})
	line(name, "clear copy", func() string {
		xs := []V{one, one, one}
		clear(xs[:2])
		ys := make([]V, 2)
		n := copy(ys, xs[1:])
		return fmt.Sprint(xs, ys, n, xs[0] == *new(V))
	})
	line(name, "slices pkg", func() string {
		xs := []V{one, one, one}
		xs = slices.Delete(xs, 0, 2)
		tail := xs[:3]
		g := slices.Grow([]V{one}, 3)[:3]
		ins := slices.Insert([]V{one}, 0, *new(V))
		return fmt.Sprint(xs, tail, g, ins, slices.Index(tail, *new(V)), slices.Contains(g, *new(V)))
	})
	line(name, "cmp.Or", func() string {
		var z V
		return fmt.Sprint(cmp.Or(z, z), cmp.Or(z, one), cmp.Or[V]() == z)
	})
	line(name, "array of", func() string {
		var a [2]V
		set(&a[1])
		b := [2]V{}
		c := [...]V{1: one}
		for i, v := range [2]V{} {
			if v != b[i] {
				return "range differs"
			}
		}
		return fmt.Sprint(a, b, c, a == b, a[0] == b[1])
	})
	line(name, "stack", func() string {
		var s Stack[V]
		v0, ok0 := s.pop()
		s.push(one)
		s.push(*new(V))
		v1, ok1 := s.pop()
		v2, ok2 := s.pop()
		v3, ok3 := s.pop()
		set(&v0)
		return fmt.Sprint(v0, ok0, v1, ok1, v2, ok2, v3, ok3)
	})
	line(name, "map miss", func() string {
		m := map[string]V{"k": one}
		v := m["x"]
		w, ok := m["x"]
		set(&v)
		return fmt.Sprint(v, w, ok, m, w == *new(V), m["y"])
	})
	line(name, "map hit", func() string {
		m := map[string]V{"k": one}
		v := m["k"]
		w, ok := m["k"]
		set(&v)
		return fmt.Sprint(v, w, ok, m, w == one)
	})
	line(name, "map empty literal", func() string {
		m := map[string]V{}
		v := m["x"]
		w, ok := m["x"]
		return fmt.Sprint(v, w, ok, len(m))
	})
	line(name, "map made", func() string {
		m := make(map[string]V)
		v, ok := m["x"]
		m["a"] = v
		return fmt.Sprint(v, ok, m)
	})
	line(name, "map made then filled", func() string {
		m := make(map[string]V)
		m["k"] = one
		v, ok := m["x"]
		delete(m, "k")
		w := m["k"]
		return fmt.Sprint(v, ok, w, len(m))
	})
	line(name, "map nil", func() string {
		var m map[string]V
		v, ok := m["x"]
		return fmt.Sprint(v, ok, m["y"])
	})
	line(name, "map of box", func() string {
		m := map[int]Box[V]{1: {v: one}}
		a := m[1]
		b, ok := m[2]
		return fmt.Sprint(a, b, ok, m[3].v, m[3].get())
	})
	line(name, "map key", func() string {
		var z V
		m := map[V]int{z: 1, one: 2}
		return fmt.Sprint(m[*new(V)], m[one], len(m))
	})
	line(name, "cache", func() string {
		c := &Cache[string, V]{m: map[string]V{"k": one}}
		a, ok := c.get("k")
		b, ok2 := c.get("x")
		set(&b)
		return fmt.Sprint(a, ok, b, ok2, c.must("k"), c.must("x"))
	})
	line(name, "cache empty", func() string {
		c := &Cache[string, V]{m: map[string]V{}}
		b, ok := c.get("x")
		var d Cache[int, V]
		e, ok2 := d.get(1)
		return fmt.Sprint(b, ok, e, ok2)
	})
	line(name, "chan value", func() string {
		ch := make(chan V, 2)
		ch <- one
		var z V
		ch <- z
		a := <-ch
		b, ok := <-ch
		return fmt.Sprint(a, b, ok)
	})
	line(name, "chan closed after use", func() string {
		ch := make(chan V, 1)
		ch <- one
		close(ch)
		a, ok := <-ch
		b, ok2 := <-ch
		c := <-ch
		set(&b)
		return fmt.Sprint(a, ok, b, ok2, c)
	})
	line(name, "chan never used", func() string {
		ch := make(chan V)
		close(ch)
		a, ok := <-ch
		return fmt.Sprint(a, ok)
	})
	line(name, "chan range select", func() string {
		ch := make(chan V, 2)
		var v V
		ok := true
		select {
		case v, ok = <-ch:
		default:
		}
		ch <- one
		close(ch)
		n := 0
		for x := range ch {
			if x == one {
				n++
			}
		}
		w, ok2 := <-ch
		return fmt.Sprint(v, ok, n, w, ok2)
	})
	line(name, "assert hit", func() string {
		var x any = one
		a, ok := x.(V)
		b := x.(V)
		set(&a)
		return fmt.Sprint(a, ok, b)
	})
	line(name, "assert miss", func() string {
		var y any = struct{}{}
		b, ok := y.(V)
		var n any
		c, ok2 := n.(V)
		return fmt.Sprint(b, ok, c, ok2)
	})
	line(name, "interface", func() string {
		var i any = *new(V)
		var z V
		sw := "other"
		switch i.(type) {
		case V:
			sw = "V"
		}
		return fmt.Sprint(i, i == any(z), i == any(one), sw)
	})
	line(name, "reflect", func() string {
		z := reflect.Zero(reflect.TypeFor[V]()).Interface().(V)
		return fmt.Sprint(z, z == *new(V), reflect.ValueOf(*new(V)).IsZero())
	})
}

func main() {
	run("[3]int", [3]int{1, 2, 3}, func(p *[3]int) { p[0] = 9 })
	run("A3", A3{1, 2, 3}, func(p *A3) { p[1] = 9 })
	run("S", S{a: [2]int{1, 2}, n: 3}, func(p *S) { p.a[1] = 9 })
	run("[2]S", [2]S{{a: [2]int{1, 2}, n: 3}}, func(p *[2]S) { p[1].a[0] = 9 })
	run("[2][2]int", [2][2]int{{1, 2}, {3, 4}}, func(p *[2][2]int) { p[1][1] = 9 })
	run("[1]string", [1]string{"s"}, func(p *[1]string) { p[0] = "nine" })
	run("P", P{a: [1]string{"x"}}, func(p *P) { p.a[0] = "nine" })
	run("int", 5, func(p *int) { *p = 9 })
	run("string", "str", func(p *string) { *p = "nine" })
}
