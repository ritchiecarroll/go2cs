// Package tables: each operation of a map and a sync.Map whose keys are types, from generic code and from other code.
package tables

import (
	"fmt"
	. "reflect"
	"sort"
	"sync"
)

type Any interface{}
type Else interface{}

func of[T any](v T) Type { return TypeOf(v) }

type counter struct {
	m  map[Type]int
	s  sync.Map
	mu sync.Mutex
}

func bump[T any](c *counter, v T) (int, any, bool) {
	t := TypeOf(v)
	c.m[t]++
	n, ok := c.s.LoadOrStore(t, c.m[t])
	return c.m[t], n, ok
}

func keys(m map[Type]int) (r []string) {
	for k, v := range m {
		r = append(r, fmt.Sprint(k.Kind(), v))
	}
	sort.Strings(r)
	return
}

func maps[T any](v T) {
	named, plain := TypeOf(v), of(v)
	_ = plain
	fmt.Println("== maps")
	m := map[Type]int{}
	m[of(v)] = 1
	m[TypeFor[T]()]++
	m[named] += 5
	fmt.Println(len(m), m[named], m[of(v)], keys(m))
	delete(m, named)
	fmt.Println(len(m), m[of(v)])
	m[named] = 3
	delete(m, of(v))
	_, ok := m[named]
	fmt.Println(len(m), ok)
	a := map[any]string{of(v): "x"}
	a[named] += "y"
	fmt.Println(len(a), a[named])
	c := &counter{m: map[Type]int{}}
	fmt.Println(bump(c, v))
	c.m[named]++
	fmt.Println(bump(c, v))
	fmt.Println(c.m[named], len(c.m))
}

func syncs[T any](v T, g func() Type, n Type) {
	fmt.Println("== sync")
	for _, p := range [][2]Type{{g(), n}, {n, g()}} {
		var s sync.Map
		s.Store(p[0], 1)
		fmt.Println(s.Swap(p[1], 2))
		fmt.Println(s.LoadOrStore(p[1], 3))
		fmt.Println(s.Load(p[0]))
		fmt.Println(s.CompareAndSwap(p[1], 2, 4), s.CompareAndSwap(p[0], 2, 5))
		fmt.Println(s.CompareAndDelete(p[1], 5), s.CompareAndDelete(p[1], 4))
		s.Store(p[1], 6)
		fmt.Println(s.LoadAndDelete(p[0]))
		s.Store(p[0], 7)
		s.Delete(p[1])
		k := 0
		s.Range(func(a, b any) bool { k++; return true })
		fmt.Println(k)
	}
	// 1 2 3, by the named type, generic code and the named one again
	var s sync.Map
	next := func(t Type) any {
		x, _ := s.LoadOrStore(t, new(int))
		*x.(*int)++
		return *x.(*int)
	}
	fmt.Println(next(n), next(g()), next(n))
	var w sync.WaitGroup
	var many sync.Map
	for i := range 8 {
		w.Add(1)
		go func() {
			defer w.Done()
			t := n
			if i%2 == 0 {
				t = g()
			}
			for range 200 {
				many.LoadOrStore(t, i)
				many.Load(t)
			}
		}()
	}
	w.Wait()
	k := 0
	many.Range(func(a, b any) bool { k++; return true })
	fmt.Println(k)
}

type info struct {
	name string
	t    Type
}

// caches are the usual shapes of a cache by type, with one type that comes from the program and from generic code.
func caches(b, g Type) {
	fmt.Println("== caches")
	for _, p := range [][2]Type{{b, g}, {g, b}} {
		count := func(m *sync.Map) (n int) { m.Range(func(k, v any) bool { n++; return true }); return }
		var names, pointers, records sync.Map
		for _, t := range p {
			names.LoadOrStore(t, t.Kind().String()+" of "+fmt.Sprint(t.NumMethod()))
			names.LoadOrStore(t, t.String())
			pointers.LoadOrStore(t, PointerTo(t))
		}
		x, _ := records.LoadOrStore(p[0], &info{p[0].String(), p[0]})
		y, loaded := records.LoadOrStore(p[1], &info{p[1].String(), p[1]})
		fmt.Println(count(&names), count(&pointers), count(&records), x == y, loaded)
		var m sync.Map
		m.Store(p[0], p[0].String())
		old, ok := m.Swap(p[1], p[1].String())
		fmt.Println(old == p[0].String(), ok, m.CompareAndSwap(p[0], p[1].String(), "x"))
		m.LoadAndDelete(p[1])
		_, ok = m.Load(p[0])
		fmt.Println(ok, count(&m))
		var all sync.Map
		for _, t := range []Type{TypeOf(1), p[0], TypeOf(""), p[1], of(1), of("")} {
			all.LoadOrStore(t, t.String())
		}
		fmt.Println(count(&all))
	}
	fmt.Println(ValueOf(b).Pointer() == ValueOf(g).Pointer(), ValueOf(b).Pointer() == ValueOf(TypeOf(1)).Pointer())
}

func two(a, b Type) {
	fmt.Println("== two names")
	m := map[Type]string{a: "a", b: "b"}
	m[a] += "1"
	fmt.Println(len(m), m[a], m[b])
	delete(m, a)
	fmt.Println(len(m), m[a] == "", m[b])
	var s sync.Map
	s.Store(a, 1)
	s.Store(b, 2)
	fmt.Println(s.Swap(a, 3))
	s.Delete(b)
	fmt.Println(s.Load(a))
	fmt.Println(s.Load(b))
}

// Run runs it.
func Run() {
	maps([]Any{1})
	maps(map[string][]<-chan int{})
	maps(func(Any) {})
	maps(1)
	syncs([]Any{}, func() Type { return of([]Any{}) }, TypeOf([]Any{}))
	syncs(map[Any]int{}, func() Type { return of(map[Any]int{}) }, TypeFor[map[Any]int]())
	syncs("", func() Type { return of("") }, TypeOf("x"))
	caches(TypeOf([]Any{}), of([]Any{}))
	caches(TypeOf([]<-chan int{}), of([]<-chan int{}))
	caches(TypeOf(""), of(""))
	two(TypeOf([]Any{}), TypeOf([]Else{}))
	two(TypeOf([]<-chan int{}), TypeOf([]chan<- int{}))
	two(TypeOf([]int{}), TypeOf([]string{}))
	m := map[any]int{}
	MapOf(TypeFor[int](), TypeFor[int]())
	v := ValueOf(m)
	v.SetMapIndex(ValueOf(of([]Any{})), ValueOf(1))
	v.SetMapIndex(ValueOf(TypeOf([]Any{})), ValueOf(2))
	fmt.Println(len(m), v.MapIndex(ValueOf(of([]Any{}))))
	v.SetMapIndex(ValueOf(TypeOf([]Any{})), Value{})
	fmt.Println(len(m))
	x := map[Type]int{of([]Any{}): 1, TypeOf(""): 2}
	y := map[Type]int{TypeOf([]Any{}): 5}
	for k, e := range y {
		x[k] = e
	}
	fmt.Println(len(x), x[TypeOf([]Any{})])
}
