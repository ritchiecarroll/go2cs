package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"time"
	"unique"
)

func try(n string, f func()) {
	defer func() { fmt.Println(n, recover()) }()
	f()
}

type K struct{ v any }
type S struct{ n int }

func (s *S) String() string { return "S" }
func (s *S) Error() string  { return "S" }

type V struct{ n int }

func (v V) String() string { return "V" }
func (v V) Error() string  { return "V" }

type F float64
type Conn interface{ Close() error }
type RC interface {
	Conn
	Read([]byte) (int, error)
}

func count(m *sync.Map) (n int) { m.Range(func(k, v any) bool { n++; return true }); return }
func has(m *sync.Map, k any) bool { _, ok := m.Load(k); return ok }

func main() {
	var m sync.Map
	try("load empty", func() { m.Load([]int{1}) })
	try("delete empty", func() { m.Delete([]int{1}) })
	try("store", func() { m.Store([]int{1}, "x") })
	try("store map", func() { m.Store(map[string]int{}, "x") })
	try("store func", func() { m.Store(func() {}, "x") })
	try("store struct", func() { m.Store(K{[]int{1}}, "x") })
	try("store struct ok", func() { m.Store(K{1}, "x") })
	try("load", func() { m.Load([]int{1}) })
	try("loadorstore", func() { m.LoadOrStore([]int{1}, 1) })
	try("delete", func() { m.Delete([]int{1}) })
	fmt.Println(count(&m))

	var p sync.Map
	s := &S{1}
	var st fmt.Stringer = s
	var er error = s
	p.Store(st, "st")
	fmt.Println("ptr:", has(&p, s), has(&p, st), has(&p, er), has(&p, &S{1}))
	p.Store(s, "s")
	p.Store(er, "er")
	x, _ := p.Load(st)
	fmt.Println("ptr n:", count(&p), x)
	var q sync.Map
	q.Store(s, 1)
	fmt.Println("ptr2:", has(&q, st), has(&q, er))
	var v sync.Map
	val := V{1}
	var vs fmt.Stringer = val
	var ve error = val
	v.Store(vs, 1)
	fmt.Println("val:", has(&v, val), has(&v, ve), has(&v, V{1}), has(&v, V{2}))
	v.Store(val, 2)
	v.Store(ve, 3)
	fmt.Println("val n:", count(&v))
	var d sync.Map
	var ds fmt.Stringer = time.Second
	d.Store(ds, 1)
	fmt.Println("dur:", has(&d, time.Second), has(&d, int64(time.Second)))
	d.Store(time.Second, 2)
	fmt.Println("dur n:", count(&d))
	var f sync.Map
	var rd io.Reader = os.Stdin
	var cl Conn = os.Stdin
	var rc RC = os.Stdin
	f.Store(cl, 1)
	fmt.Println("file:", has(&f, os.Stdin), has(&f, rd), has(&f, rc), has(&f, rc.(Conn)))
	var g sync.Map
	r := strings.NewReader("")
	g.Store(io.Reader(r), 1)
	fmt.Println("reader:", has(&g, r), has(&g, io.Seeker(r)))
	var n sync.Map
	nan := math.NaN()
	n.Store(nan, 1)
	n.Store(nan, 2)
	n.Store(F(nan), 1)
	n.Store(F(nan), 1)
	n.Store([1]float64{nan}, 1)
	n.Store([1]float64{nan}, 1)
	fmt.Println("nan:", count(&n), has(&n, nan))
	n.Clear()
	n.Store(0.0, 1)
	n.Store(math.Copysign(0, -1), 2)
	fmt.Println("zero:", count(&n))
	n.Clear()
	n.Store(1, 1)
	n.Store(int64(1), 1)
	n.Store([2]int{}, 1)
	n.Store([3]int{}, 1)
	n.Store(K{1}, 1)
	n.Store(K{int8(1)}, 1)
	n.Store(K{st}, 1)
	fmt.Println("types:", count(&n), has(&n, [4]int{}), has(&n, K{s}), has(&n, K{er}))
	// CAS values
	var c sync.Map
	c.Store("k", st)
	fmt.Println("cas:", c.CompareAndSwap("k", er, "new"))
	c.Store("k", error(errors.ErrUnsupported))
	fmt.Println("cad:", c.CompareAndDelete("k", errors.ErrUnsupported))
	c.Store("k", nan)
	fmt.Println("cas nan:", c.CompareAndSwap("k", nan, 1))
	c.Store("k", vs)
	fmt.Println("cas val:", c.CompareAndSwap("k", val, 1))
	c.Store("k", [2]int{})
	fmt.Println("cas arr:", c.CompareAndSwap("k", [3]int{}, 1))
	// unique
	fmt.Println("unique:", unique.Make[any](st) == unique.Make[any](s), unique.Make(1.0) == unique.Make(1.0), unique.Make(nan) == unique.Make(nan), unique.Make[any]([2]int{}) == unique.Make[any]([3]int{}), unique.Make([2]string{"a"}) == unique.Make([2]string{"a"}))
	// ordinary map control
	mm := map[any]int{st: 1}
	mm[er]++
	mm[s]++
	mm[vs]++
	mm[val]++
	fmt.Println("map:", len(mm), mm[s])
}
