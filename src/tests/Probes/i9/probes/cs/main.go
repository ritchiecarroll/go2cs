package main

import (
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"
)

type T struct {
	n    int
	next *T
}
type box struct {
	p    *T
	m    map[string]int
	c    chan int
	u    uintptr
	up   unsafe.Pointer
	arr  [2]*T
	in   struct{ q *T }
	list []*T
}
type cell struct {
	w unsafe.Pointer
	n int
}
type two struct{ a, b unsafe.Pointer }
type UP unsafe.Pointer

var global *T

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+": panic:", r)
		}
	}()
	fmt.Println(name + ": " + f())
}

func n(p *T) int {
	if p == nil {
		return -1
	}
	return p.n
}

func (b *box) set(t *T)          { *(*unsafe.Pointer)(unsafe.Pointer(&b.p)) = unsafe.Pointer(t) }
func (t *T) publish(slot **T)    { atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(slot)), unsafe.Pointer(t)) }
func setAny(slot **T, w unsafe.Pointer) { *(*unsafe.Pointer)(unsafe.Pointer(slot)) = w }
func gen[E any](slot **E, v *E) *E {
	old := atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(slot)), unsafe.Pointer(v))
	return (*E)(old)
}
func word(t *T) unsafe.Pointer { return unsafe.Pointer(t) }

func stores() {
	try("plain", func() string {
		a, b := &T{n: 1}, &T{n: 2}
		var p *T
		*(*unsafe.Pointer)(unsafe.Pointer(&p)) = unsafe.Pointer(a)
		s := fmt.Sprint(n(p), p == a)
		*(*unsafe.Pointer)(unsafe.Pointer(&p)) = word(b)
		s += fmt.Sprint(n(p), p == b)
		*(*unsafe.Pointer)(unsafe.Pointer(&p)) = nil
		return s + fmt.Sprint(p == nil)
	})
	try("fields", func() string {
		a, b := &T{n: 1}, &box{list: make([]*T, 2)}
		b.set(a)
		*(*unsafe.Pointer)(unsafe.Pointer(&b.arr[1])) = unsafe.Pointer(a)
		*(*unsafe.Pointer)(unsafe.Pointer(&b.in.q)) = unsafe.Pointer(&T{n: 3})
		*(*unsafe.Pointer)(unsafe.Pointer(&b.list[1])) = unsafe.Pointer(&T{n: 4})
		*(*unsafe.Pointer)(unsafe.Pointer(&global)) = unsafe.Pointer(&T{n: 5})
		*(*unsafe.Pointer)(unsafe.Pointer(&a.next)) = unsafe.Pointer(a)
		return fmt.Sprint(n(b.p), n(b.arr[0]), n(b.arr[1]), n(b.in.q), n(b.list[1]), n(global), a.next.next == a)
	})
	try("through a parameter", func() string {
		var p, q, r *T
		(&T{n: 7}).publish(&p)
		setAny(&q, unsafe.Pointer(p))
		setAny(&r, word(nil))
		o := gen(&p, &T{n: 8})
		k := 5
		var kp *int
		ok := gen(&kp, &k) == nil
		return fmt.Sprint(n(p), n(q), r == nil, n(o), *kp, ok)
	})
	try("another type's word", func() string {
		type V struct {
			n    int
			next *V
		}
		var p *T
		*(*unsafe.Pointer)(unsafe.Pointer(&p)) = unsafe.Pointer(&V{n: 9})
		x := [3]int{4, 5, 6}
		var ip *int
		*(*unsafe.Pointer)(unsafe.Pointer(&ip)) = unsafe.Pointer(&x[1])
		*ip = 50
		*(*unsafe.Pointer)(unsafe.Pointer(&ip)) = unsafe.Add(unsafe.Pointer(&x[0]), 16)
		*ip++
		return fmt.Sprint(n(p), x)
	})
	try("uintptr slot", func() string {
		k := 5
		b := &box{}
		*(*unsafe.Pointer)(unsafe.Pointer(&b.u)) = unsafe.Pointer(&k)
		s := fmt.Sprint(b.u == uintptr(unsafe.Pointer(&k)))
		*(*unsafe.Pointer)(unsafe.Pointer(&b.u)) = nil
		runtime.KeepAlive(&k)
		return s + fmt.Sprint(b.u)
	})
	try("map and chan slots", func() string {
		b := &box{m: map[string]int{"a": 1}, c: make(chan int, 1)}
		m2 := map[string]int{"b": 2}
		*(*unsafe.Pointer)(unsafe.Pointer(&b.m)) = *(*unsafe.Pointer)(unsafe.Pointer(&m2))
		b.m["c"] = 3
		*(*unsafe.Pointer)(unsafe.Pointer(&b.c)) = nil
		s := fmt.Sprint(m2, b.c == nil)
		*(*unsafe.Pointer)(unsafe.Pointer(&b.m)) = nil
		return s + fmt.Sprint(b.m == nil, len(m2))
	})
	try("unsafe.Pointer slot", func() string {
		k := 5
		b := &box{}
		*(*unsafe.Pointer)(unsafe.Pointer(&b.up)) = unsafe.Pointer(&k)
		atomic.StorePointer(&b.up, unsafe.Pointer(&k))
		old := atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&b.up)), nil)
		var u UP
		*(*unsafe.Pointer)(unsafe.Pointer(&u)) = unsafe.Pointer(&k)
		return fmt.Sprint(*(*int)(old), b.up == nil, *(*int)(unsafe.Pointer(u)))
	})
	try("deferred", func() (s string) {
		var p *T
		a := &T{n: 1}
		func() {
			defer atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&p)), unsafe.Pointer(a))
			a = &T{n: 2}
			s = fmt.Sprint(n(p))
		}()
		var wg sync.WaitGroup
		wg.Add(1)
		var q *T
		go func() { defer wg.Done(); atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&q)), unsafe.Pointer(a)) }()
		wg.Wait()
		return s + fmt.Sprint(n(p), n(q))
	})
}

func loads() {
	try("load", func() string {
		a := &T{n: 1}
		b := &box{p: a}
		w := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&b.p)))
		z := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&b.in.q)))
		t := (*T)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&b.p))))
		var i any = w
		_, isP := i.(unsafe.Pointer)
		return fmt.Sprint((*T)(w) == a, w == unsafe.Pointer(a), z == nil, (*T)(z) == nil, t.n, isP, uintptr(w) == uintptr(unsafe.Pointer(a)), fmt.Sprintf("%p", w) == fmt.Sprintf("%p", a), n((*T)(z)))
	})
	try("cas", func() string {
		a, c := &T{n: 1}, &T{n: 2}
		b := &box{p: a}
		s := (*unsafe.Pointer)(unsafe.Pointer(&b.p))
		_ = s
		x := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&b.p)), unsafe.Pointer(c), unsafe.Pointer(c))
		y := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&b.p)), unsafe.Pointer(a), unsafe.Pointer(c))
		z := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&b.p)), unsafe.Pointer(b.p), nil)
		w := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&b.p)), nil, word(a))
		arr := []T{{n: 5}, {n: 6}}
		b.p = &arr[1]
		v := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&b.p)), unsafe.Pointer(&arr[1]), unsafe.Pointer(&arr[0]))
		return fmt.Sprint(x, y, z, w, v, n(b.p), b.p == &arr[0])
	})
}

type stack struct{ head *T }

func (s *stack) push(t *T) {
	for {
		h := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&s.head)))
		t.next = (*T)(h)
		if atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&s.head)), h, unsafe.Pointer(t)) {
			return
		}
	}
}
func (s *stack) pop() *T {
	for {
		h := (*T)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&s.head))))
		if h == nil {
			return nil
		}
		x := (*T)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&h.next))))
		if atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&s.head)), unsafe.Pointer(h), unsafe.Pointer(x)) {
			return h
		}
	}
}

func contention() {
	try("stack under collection", func() string {
		var s stack
		var wg sync.WaitGroup
		var sum, count atomic.Int64
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 1; i <= 4000; i++ {
					s.push(&T{n: i})
					if i%2 == 0 {
						if t := s.pop(); t != nil {
							sum.Add(int64(t.n))
							count.Add(1)
						}
					}
					if g == 0 && i%200 == 0 {
						runtime.GC()
					}
				}
			}()
		}
		wg.Wait()
		for t := s.pop(); t != nil; t = s.pop() {
			sum.Add(int64(t.n))
			count.Add(1)
		}
		return fmt.Sprint(count.Load(), sum.Load(), s.head == nil)
	})
	try("swap chain", func() string {
		var slot *T
		var wg sync.WaitGroup
		var sum atomic.Int64
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 1; i <= 5000; i++ {
					old := (*T)(atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&slot)), unsafe.Pointer(&T{n: i})))
					if old != nil {
						sum.Add(int64(old.n))
					}
					if g == 1 && i%500 == 0 {
						runtime.GC()
					}
				}
			}()
		}
		wg.Wait()
		return fmt.Sprint(sum.Load() + int64(slot.n))
	})
	try("only the slot holds it", func() string {
		var slot *T
		ok := 0
		for i := 0; i < 50; i++ {
			atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&slot)), unsafe.Pointer(&T{n: i, next: &T{n: -i}}))
			runtime.GC()
			_ = make([]byte, 1<<16)
			t := (*T)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&slot))))
			if t.n == i && t.next.n == -i {
				ok++
			}
		}
		return fmt.Sprint(ok)
	})
}

func literals() {
	try("literal", func() string {
		k := 5
		w := unsafe.Pointer(&k)
		a, b := cell{w, 1}, cell{w: w, n: 1}
		var z unsafe.Pointer
		c := cell{z, 2}
		d := cell{nil, 2}
		m := map[cell]int{a: 1}
		m[b]++
		m[cell{w, 2}]++
		p := &two{w, unsafe.Pointer(uintptr(w))}
		s := []cell{{w, 1}, {z, 2}}
		return fmt.Sprint(a == b, c == d, c.w == nil, *(*int)(a.w), len(m), m[a], p.a == p.b, s[0] == a, s[1].w == nil, uintptr(a.w) == uintptr(w), fmt.Sprintf("%p", a.w) == fmt.Sprintf("%p", &k), a.w == b.w)
	})
	try("literal keeps it alive", func() string {
		ok := 0
		for i := 0; i < 50; i++ {
			c := cell{word(&T{n: i, next: &T{n: 9}}), i}
			runtime.GC()
			_ = make([]byte, 1<<16)
			if t := (*T)(c.w); t.n == i && t.next.n == 9 {
				ok++
			}
		}
		return fmt.Sprint(ok)
	})
}

type S struct {
	A int
	B string
	C [3]int
	D *int
	E any
}

func reflection() {
	try("reflect values", func() string {
		k := 3
		s := &S{1, "b", [3]int{1, 2, 3}, &k, 4}
		v := reflect.ValueOf(s).Elem()
		f, g := v.Field(0), v.Field(0)
		m := map[reflect.Value]int{f: 1}
		m[g]++
		m[v.Field(1)]++
		v.Field(0).SetInt(9)
		v.Field(2).Index(1).SetInt(20)
		v.Field(4).Set(reflect.ValueOf("e"))
		c := v.Field(0).Convert(reflect.TypeOf(int64(0)))
		z := reflect.New(reflect.TypeOf(0)).Elem()
		z.SetInt(5)
		return fmt.Sprint(f == g, len(m), m[f], *s.D, s.A, s.B, s.C, s.E, c.Int(), z.Int(), v.Field(0).Addr().Pointer() == uintptr(unsafe.Pointer(&s.A)), v.Field(0).UnsafeAddr() == uintptr(unsafe.Pointer(&s.A)),
			v.Field(0).Addr().UnsafePointer() == unsafe.Pointer(&s.A), v.Field(3).Pointer() == uintptr(unsafe.Pointer(&k)), v.Field(0) == v.Field(0), v.Field(0) == v.Field(1))
	})
	try("reflect map and slice", func() string {
		m := map[string]S{"k": {A: 1, C: [3]int{7, 8, 9}}}
		v := reflect.ValueOf(m)
		e := v.MapIndex(reflect.ValueOf("k"))
		sl := reflect.ValueOf([]S{{A: 2}, {A: 3}})
		sl.Index(1).Field(0).SetInt(30)
		ar := reflect.ValueOf(&[2]string{"x", "y"}).Elem()
		sub := ar.Slice(0, 1)
		ar.Index(0).SetString("xx")
		conv := reflect.ValueOf([]int{1, 2, 3}).Convert(reflect.TypeOf([2]int{}))
		cp := reflect.ValueOf([]int{1, 2, 3}).Convert(reflect.TypeOf(&[2]int{}))
		cp.Elem().Index(0).SetInt(11)
		return fmt.Sprint(e.Field(0).Int(), e.Field(2).Index(2), sl.Interface(), sub, conv, cp.Elem(), reflect.Zero(reflect.TypeOf(S{})).Field(1).Len())
	})
	try("reflect call", func() string {
		f := reflect.ValueOf(func(a S, b *T, c any) (S, error) { a.A++; b.n++; return a, nil })
		t := &T{n: 1}
		r := f.Call([]reflect.Value{reflect.ValueOf(S{A: 1}), reflect.ValueOf(t), reflect.Zero(reflect.TypeOf((*any)(nil)).Elem())})
		mk := reflect.MakeFunc(f.Type(), func(a []reflect.Value) []reflect.Value { return []reflect.Value{a[0], reflect.Zero(f.Type().Out(1))} })
		g := mk.Interface().(func(S, *T, any) (S, error))
		x, e := g(S{A: 5}, nil, nil)
		return fmt.Sprint(r[0].Field(0), r[1].IsNil(), t.n, x.A, e)
	})
	try("reflect up", func() string {
		k := 3
		up := unsafe.Pointer(&k)
		v := reflect.ValueOf(up)
		w := reflect.ValueOf(&up).Elem()
		w.SetPointer(nil)
		return fmt.Sprint(v.UnsafePointer() == unsafe.Pointer(&k), v.Pointer() == uintptr(unsafe.Pointer(&k)), v.Interface() == any(unsafe.Pointer(&k)), up == nil, w.IsNil(), v.Kind(), reflect.DeepEqual(v.Interface(), any(unsafe.Pointer(&k))))
	})
	try("released", func() string {
		var freed atomic.Int32
		hold := make([]reflect.Value, 0, 20)
		for i := 0; i < 20; i++ {
			func() {
				s := &S{A: i, B: fmt.Sprint(i)}
				runtime.SetFinalizer(s, func(*S) { freed.Add(1) })
				v := reflect.ValueOf(s).Elem().Field(0)
				if i%2 == 0 {
					hold = append(hold, v)
				} else {
					_ = v.Int()
				}
				atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&global)), nil)
			}()
		}
		for i := 0; i < 50 && freed.Load() < 9; i++ {
			runtime.GC()
			runtime.Gosched()
		}
		held := freed.Load() <= 10
		t := 0
		for _, v := range hold {
			t += int(v.Int())
		}
		hold = nil
		for i := 0; i < 50 && freed.Load() < 18; i++ {
			runtime.GC()
			runtime.Gosched()
		}
		return fmt.Sprint(held, t, freed.Load() >= 17)
	})
}

func main() {
	stores()
	loads()
	contention()
	literals()
	reflection()
}
