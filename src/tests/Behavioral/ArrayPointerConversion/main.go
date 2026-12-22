// Go's conversion of a pointer to an array type to a pointer to another array type with the same underlying type is
// the same pointer: equal to itself converted again, one map key, nil for nil, and a write through it reaches the array.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
	"weak"
)

type arr [3]int
type sib [3]int
type chain arr
type names [2]string
type pair [2]int
type grid [2]arr

type holder struct {
	tag string
	s   arr
	raw [3]int
}

type wrap struct {
	p *[3]int
	q *sib
}

func (a *arr) sum() int { return a[0] + a[1] + a[2] }

func scale(dst, src *[3]int, by int) {
	for i := range dst {
		dst[i] = src[i] * by
	}
}

func bump(p *arr) { p[0]++ }

func isNil(p *[3]int) bool { return p == nil }

func keep(p *arr) *[3]int { return (*[3]int)(p) }

func view[E any](p *[3]E) *[3]E { return p }

// lifetime: a finalizer, a cleanup and a weak pointer made from a converted pointer are the array's, and wait for it.
func lifetime() {
	x := new(arr)
	x[1] = 5
	c := (*[3]int)(x)
	fmt.Println("printed", fmt.Sprintf("%p", c) == fmt.Sprintf("%p", x), fmt.Sprintf("%p", c) == fmt.Sprintf("%v", unsafe.Pointer(x)),
		*(*[3]int)(unsafe.Pointer(c)), (*arr)(unsafe.Pointer(c)) == x)

	ran := make(chan string, 4)
	runtime.SetFinalizer(c, func(q *[3]int) { ran <- fmt.Sprint("finalizer ", *q) })
	runtime.AddCleanup((*sib)(x), func(n int) { ran <- fmt.Sprint("cleanup ", n) }, 7)
	w, again := weak.Make(c), weak.Make((*[3]int)(x))
	c = nil
	for range 3 {
		runtime.GC()
	}
	select {
	case r := <-ran:
		fmt.Println("early", r)
	default:
		fmt.Println("held", w.Value() == (*[3]int)(x), w == again)
	}
	runtime.KeepAlive(x)
	runtime.SetFinalizer(x, nil)
}

func main() {
	b := arr{4, 5, 6}
	p := (*[3]int)(&b)

	// One pointer, however often it is converted.
	fmt.Println("same", p == (*[3]int)(&b), (*sib)(&b) == (*sib)(&b), (*sib)(p) == (*sib)(&b))
	fmt.Println("back", (*arr)(p) == &b, (*arr)((*sib)(p)) == &b, (*arr)(p).sum())
	fmt.Println("chain", (*chain)(&b) == (*chain)(&b), (*arr)((*chain)(&b)) == &b, (*[3]int)((*chain)(&b)) == p)
	other := b
	fmt.Println("other", p == (*[3]int)(&other), (*sib)(&b) == (*sib)(&other))
	m := map[*[3]int]string{p: "b"}
	fmt.Println("key", m[(*[3]int)(&b)], m[keep(&b)], len(m[(*[3]int)(&other)]))
	fmt.Println("element", &(*[3]int)(&b)[1] == &b[1], &p[2] == &b[2])
	fmt.Println("number", unsafe.Pointer(p) == unsafe.Pointer(&b), uintptr(unsafe.Pointer(p)) == uintptr(unsafe.Pointer(&b)))

	// Nil converts to nil.
	var np *arr
	var nu *[3]int
	fmt.Println("nil", (*[3]int)(np) == nil, (*sib)(np) == nil, (*arr)(nu) == nil, isNil((*[3]int)(np)), len((*[3]int)(np)))

	// Writes, both ways.
	p[0] = 40
	b[1] = 50
	(*sib)(&b)[2] = 60
	fmt.Println("write", b, *p, *(*sib)(p))
	*p = [3]int{7, 8, 9}
	fmt.Println("whole", b)
	older, cut := (*sib)(&b), (*[3]int)(&b)[1:]
	v3 := [3]int{70, 80, 90}
	*(*[3]int)(&b) = v3
	v3[0] = 0
	fmt.Println("whole again", b, *older, *p, cut)
	b = arr{1, 2, 3}
	fmt.Println("assigned", *p, p[:2])
	*(*sib)(&b), other = sib{5, 5, 5}, arr{6, 6, 6}
	fmt.Println("tuple", b, other)

	// The unnamed array's pointer as the defined type's.
	a := [3]int{1, 2, 3}
	bump((*arr)(&a))
	d := (*arr)(&a)
	d[2] = 30
	*(*arr)(&a) = arr{a[2], a[1], a[0]}
	fmt.Println("unnamed", a, d.sum(), d == (*arr)(&a), (*arr)(unsafe.Pointer(&a)) == d)

	// A field, an element, and an array that has never been written.
	h := holder{tag: "h"}
	h.reset()
	(*arr)(&h.raw)[1] = 2
	fmt.Println("field", h, (*[3]int)(&h.s) == (*[3]int)(&h.s), (*arr)(&h.raw) == (*arr)(&h.raw))
	fmt.Println("field number", unsafe.Pointer((*[3]int)(&h.s)) == unsafe.Pointer(&h.s), unsafe.Pointer((*arr)(&h.raw)) == unsafe.Pointer(&h.raw))
	rows := make([]arr, 2)
	(*[3]int)(&rows[1])[0] = 1
	rows[0] = arr{9, 9, 9}
	fmt.Println("row", rows, (*[3]int)(&rows[1]) == (*[3]int)(&rows[1]), (*[3]int)(&rows[0]) == (*[3]int)(&rows[1]))
	var g grid
	(*[2]arr)(&g)[1][2] = 7
	(*[3]int)(&g[0])[0] = 8
	fmt.Println("grid", g)
	var n names
	(*[2]string)(&n)[1] = "x"
	fmt.Printf("%q %v\n", n, (*[2]string)(&n) == (*[2]string)(&n))
	fresh := new(arr)
	(*[3]int)(fresh)[1] = 1
	fmt.Println("fresh", *fresh)

	// A weak pointer made from the converted pointer lives as long as the array.
	held := weak.Make((*[3]int)(fresh))
	runtime.GC()
	runtime.GC()
	fmt.Println("weak", held.Value() != nil, held.Value() == (*[3]int)(fresh))
	runtime.KeepAlive(fresh)

	lifetime()

	// Passed straight to a function, in a struct literal, in an interface.
	var dst arr
	src := sib{1, 2, 3}
	scale((*[3]int)(&dst), (*[3]int)(&src), 10)
	fmt.Println("passed", dst, isNil((*[3]int)(&dst)), keep(&dst) == (*[3]int)(&dst))
	w := wrap{p: (*[3]int)(&dst), q: (*sib)(&dst)}
	w.p[0], w.q[1] = 11, 22
	fmt.Println("literal", dst, w == wrap{(*[3]int)(&dst), (*sib)(&dst)})
	var i any = (*[3]int)(&dst)
	back, ok := i.(*[3]int)
	_, isArr := i.(*arr)
	fmt.Println("interface", ok, isArr, back == w.p, i == any((*[3]int)(&dst)))
	fmt.Printf("%T %T %T %v\n", p, (*sib)(p), d, p)
	fmt.Println("generic", view((*[3]int)(&dst)) == w.p)

	// Two lengths from one start are two types, so two pointers, in an interface and as map keys.
	run := []int{1, 2, 3, 4}
	two, three := any((*[2]int)(run)), any((*[3]int)(run))
	ctwo, cthree := any((*[2]int)((*pair)(run))), any((*[3]int)((*arr)(run)))
	fmt.Println("lengths", two == three, ctwo == cthree, two == cthree, ctwo == three)
	kinds := map[any]int{two: 2, three: 3}
	kinds[cthree]++
	fmt.Println("length keys", kinds[two], kinds[any((*[4]int)(run))])
	conv2 := map[any]string{ctwo: "two", cthree: "three"}
	fmt.Println("converted length keys", len(conv2), conv2[ctwo], conv2[cthree])

	// reflect.
	v := reflect.ValueOf((*[3]int)(&dst))
	v.Elem().Index(2).SetInt(33)
	fmt.Println("reflect", dst, v.Type(), v.Elem().Len(), v.Pointer() == reflect.ValueOf(&dst).Pointer())
	v.Elem().Set(reflect.ValueOf([3]int{4, 4, 4}))
	fmt.Println("set", dst, reflect.ValueOf(&dst).Convert(v.Type()).Interface() == i)
	reflect.ValueOf(&dst).Convert(v.Type()).Elem().Set(reflect.ValueOf([3]int{5, 6, 7}))
	fmt.Println("convert set", dst, *w.p, *w.q, v.Elem().Interface())
	conv := v.Convert(reflect.TypeOf((*chain)(nil))).Interface().(*chain)
	conv[2] = 6
	fmt.Println("convert", dst, conv == (*chain)(&dst), v.Convert(reflect.TypeOf(&dst)).Interface() == any(&dst))
	fmt.Println("nil type", reflect.TypeOf((*[3]int)(np)), reflect.TypeOf((*[3]int)(np)).Elem().Len(), reflect.ValueOf((*sib)(np)).IsNil())

	// Ranged, sliced and measured where it is written.
	total := 0
	for _, x := range (*[3]int)(&dst) {
		total += x
	}
	s := (*[3]int)(&dst)[1:]
	s[0] = 1
	fmt.Println("ranged", total, dst, len((*[3]int)(&dst)), cap(s))
	f := func() *sib { return (*sib)(&dst) }
	f()[0] = 100
	defer func(q *[3]int) { fmt.Println("deferred", *q, recover() != nil) }((*[3]int)(&dst))
	fmt.Println((*[3]int)(np)[0])
}
