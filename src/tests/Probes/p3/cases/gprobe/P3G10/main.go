// Review probe: unusual generic structs that promote another package's methods.
package main

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"time"
)

type cache[K comparable, V any] struct {
	sync.RWMutex
	m map[K]V
}

// A type parameter named like a type of the promoted signatures.
type dur[Duration any] struct {
	time.Time
	d Duration
}

// A constraint that names another parameter, a union, and one with a method.
type keyed[K comparable, S ~[]K] struct {
	sync.Mutex
	s S
}

type num interface{ ~int | ~float64 }

type sum[N num] struct {
	sync.Mutex
	total N
}

func (s *sum[N]) Add(n N) N {
	s.Lock()
	defer s.Unlock()
	s.total += n
	return s.total
}

type named interface {
	comparable
	fmt.Stringer
}

type byName[N named] struct {
	strings.Builder
	n N
}

type id int

func (i id) String() string { return fmt.Sprint("id", int(i)) }

// A pointer embed and a value embed of two packages at once.
type both[T any] struct {
	*bytes.Buffer
	sync.Mutex
	v T
}

// A struct that points to itself.
type node[T any] struct {
	sync.Mutex
	next *node[T]
	v    T
}

// An alias, a generic alias, and a defined type over an instantiation.
type sc = cache[string, int]
type gsc[V any] = cache[string, V]
type defined cache[string, int]
type definedG[V any] cache[int, V]

type byPointer[T any] struct{ *cache[string, T] }

func isLocker(v any) bool   { _, ok := v.(sync.Locker); return ok }
func isStringer(v any) bool { _, ok := v.(fmt.Stringer); return ok }

func try(f func()) (r string) {
	defer func() {
		if e := recover(); e != nil {
			r = fmt.Sprint(e)
		}
	}()
	f()
	return "no panic"
}

func main() {
	at := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	d := dur[time.Duration]{at, time.Hour}
	fmt.Println("01", d.Add(d.d).Hour(), d.Sub(at.Add(-time.Minute)), d, isStringer(d))
	d2 := dur[string]{at, "s"}
	fmt.Println("02", d2.Add(time.Minute).Minute(), d2.Truncate(time.Hour).Minute(), isStringer(&d2))

	k := keyed[string, []string]{s: []string{"a"}}
	fmt.Println("03", isLocker(&k), isLocker(k), k.TryLock(), k.TryLock())
	var s sum[float64]
	var l sync.Locker = &s
	fmt.Println("04", s.Add(1.5), s.Add(2), isLocker(&s))
	l.Lock()
	fmt.Println("05", s.TryLock())
	l.Unlock()

	b := byName[id]{n: 7}
	b.WriteString(b.n.String())
	fmt.Fprintf(&b, "-%d", b.Len())
	fmt.Println("06", b.String(), isStringer(&b), isStringer(b), b.Len())

	bo := both[int]{Buffer: &bytes.Buffer{}, v: 1}
	bo.WriteString("x")
	bo.Lock()
	fmt.Println("07", bo.String(), bo.TryLock(), isLocker(&bo), isLocker(bo), isStringer(bo), isStringer(&bo), bo.Len())
	bo.Unlock()

	n := &node[string]{v: "a"}
	n.next = &node[string]{v: "b"}
	for p := n; p != nil; p = p.next {
		sync.Locker(p).Lock()
	}
	fmt.Println("08", n.TryLock(), n.next.TryLock(), isLocker(n), isLocker(*n))

	var a sc
	var g gsc[bool]
	var df defined
	var dg definedG[string]
	for i, l := range []sync.Locker{&a, &g, &df, &dg} {
		l.Lock()
		fmt.Print(i, " ")
	}
	fmt.Println("09", a.TryLock(), g.TryRLock(), df.TryLock(), dg.TryRLock(), isLocker(df), isLocker(&dg))

	c1 := cache[string, []int]{}
	c2 := cache[[2]int, func() int]{}
	c4 := cache[string, *cache[int, bool]]{m: map[string]*cache[int, bool]{"in": {}}}
	c5 := cache[string, map[string][]byte]{}
	c6 := cache[id, chan int]{}
	for i, l := range []sync.Locker{&c1, &c2, &c4, &c5, &c6, c4.m["in"]} {
		l.Lock()
		fmt.Print(i, " ")
	}
	fmt.Println("10", c1.TryLock(), c2.TryLock(), c4.TryLock(), c5.TryLock(), c6.TryLock(), c4.m["in"].TryLock())

	var nilp byPointer[int]
	fmt.Println("11", isLocker(nilp), isLocker(&nilp))
	fmt.Println("12", try(func() { nilp.Lock() }))
	fmt.Println("13", try(func() { sync.Locker(nilp).Lock() }))
	fmt.Println("14", try(func() { f := nilp.TryLock; f() }))
	var nb both[int]
	fmt.Println("15", try(func() { nb.WriteString("x") }), try(func() { nb.Lock() }), nb.TryLock())

	e1, e2 := dur[int]{at, 1}, dur[int]{at, 1}
	fmt.Println("16", any(e1) == any(e2), any(e1) == any(dur[int]{at, 2}), any(e1) == any(dur[int8]{at, 1}), e1 == e2)
	set := map[any]int{e1: 1}
	set[e2]++
	fmt.Println("17", len(set), set[e1])
	fmt.Printf("18 %v %+v\n", k.s, sum[int]{total: 3}.total)
	fmt.Printf("19 %T %T %T %T\n", d, &s, a, dg)
}
